package chat

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"yuan_chat/internal/config"
	"yuan_chat/internal/dao"
	"yuan_chat/internal/dto/request"
	"yuan_chat/internal/model"
	myKafka "yuan_chat/internal/service/kafka"
	"yuan_chat/pkg/constants"
	"yuan_chat/pkg/enum"
	"yuan_chat/pkg/zlog"

	"github.com/gin-gonic/gin"
	"github.com/segmentio/kafka-go"

	"github.com/gorilla/websocket"
)

type MessageBack struct {
	Message []byte
	Uuid    string
}

type Client struct {
	Conn     *websocket.Conn
	Uuid     string
	SendTo   chan []byte       // to server
	SendBack chan *MessageBack // to client
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  2048,
	WriteBufferSize: 2048,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

var ctx = context.Background()

var messageMode = config.GetConfig().KafkaConfig.MessageMode

func (c *Client) Read() {
	zlog.Info("ws read goroutine start")
	for {
		_, jsonMessage, err := c.Conn.ReadMessage()
		if err != nil {
			zlog.Error("ws read message error: " + err.Error())
			return // break the websocket connection
		} else {
			var message = request.ChatMessageRequest{}
			if err := json.Unmarshal(jsonMessage, &message); err != nil {
				zlog.Error("ws unmarshal message error: " + err.Error())
			}

			if messageMode == "channel" {
				for len(ChatServer.Transmit) < constants.CHANNEL_SIZE && len(c.SendTo) > 0 {
					sendToMessage := <-c.SendTo
					ChatServer.SendMessageToTransmit(sendToMessage)
				}

				if len(ChatServer.Transmit) < constants.CHANNEL_SIZE {
					ChatServer.SendMessageToTransmit(jsonMessage)
				} else if len(c.SendTo) < constants.CHANNEL_SIZE {
					c.SendTo <- jsonMessage
				} else {
					if err := c.Conn.WriteMessage(websocket.TextMessage, []byte("server busy, message dropped, please try again later")); err != nil {
						zlog.Error("ws write message error: " + err.Error())
					}
				}
			} else {
				if err := myKafka.KafkaService.Writer.WriteMessages(ctx, kafka.Message{
					Key:   []byte(strconv.Itoa(config.GetConfig().KafkaConfig.Partitions)),
					Value: jsonMessage,
				}); err != nil {
					zlog.Error("kafka write message error: " + err.Error())
				}
				zlog.Info("kafka write message success")
			}
		}
	}
}

// Read messages from send channel and write to websocket connection
func (c *Client) Write() {
	zlog.Info("ws write goroutine start")
	for messageBack := range c.SendBack {
		err := c.Conn.WriteMessage(websocket.TextMessage, messageBack.Message)
		if err != nil {
			zlog.Error("ws write message error: " + err.Error())
			return // break the websocket connection
		}

		if res := dao.GormDB.Model(&model.Message{}).Where("uuid = ?", messageBack.Uuid).Update("status", enum.MessageStatusSent); res.Error != nil {
			zlog.Error("update message status error: " + res.Error.Error())
		}
	}
}

func ClientLogin(c *gin.Context, clientId string) {
	kafkaConfig := config.GetConfig().KafkaConfig
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		zlog.Error(err.Error())
	}

	client := &Client{
		Conn:     conn,
		Uuid:     clientId,
		SendTo:   make(chan []byte, constants.CHANNEL_SIZE),
		SendBack: make(chan *MessageBack, constants.CHANNEL_SIZE),
	}

	if kafkaConfig.MessageMode == "channel" {
		ChatServer.SendClientToLogin(client)
	} else {
		KafkaChatServer.SendClientToLogin(client)
	}

	go client.Read()
	go client.Write()

	zlog.Info("ws client login success: " + clientId)
}

func ClientLogout(clientId string) (int, string) {
	kafkaConfig := config.GetConfig().KafkaConfig
	client := ChatServer.Clients[clientId]
	if client != nil {
		if kafkaConfig.MessageMode == "channel" {
			ChatServer.SendClientToLogout(client)
		} else {
			KafkaChatServer.SendClientToLogout(client)
		}

		if err := client.Conn.Close(); err != nil {
			zlog.Error(err.Error())
			return -1, constants.SYSTEM_ERROR
		}
		close(client.SendTo)
		close(client.SendBack)
	}
	return 0, "successfully logged out"
}
