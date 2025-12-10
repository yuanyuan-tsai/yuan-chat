package chat

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"
	"yuan_chat/internal/dao"
	"yuan_chat/internal/dto/request"
	"yuan_chat/internal/dto/response"
	"yuan_chat/internal/model"
	"yuan_chat/internal/service/kafka"
	RedisDB "yuan_chat/internal/service/redis"
	"yuan_chat/pkg/constants"
	"yuan_chat/pkg/enum"
	"yuan_chat/pkg/util/random"
	"yuan_chat/pkg/zlog"

	"github.com/go-redis/redis/v8"
	"github.com/gorilla/websocket"
)

type KafkaServer struct {
	Clients map[string]*Client
	Mutex   *sync.Mutex
	Login   chan *Client
	Logout  chan *Client
}

var KafkaChatServer *KafkaServer

func init() {
	KafkaChatServer = &KafkaServer{
		Clients: make(map[string]*Client),
		Mutex:   &sync.Mutex{},
		Login:   make(chan *Client),
		Logout:  make(chan *Client),
	}
}

func (s *KafkaServer) Start() {
	defer func() {
		if r := recover(); r != nil {
			zlog.Error(fmt.Sprintf("kafka chat server panic: %v", r))
		}
		close(s.Login)
		close(s.Logout)
	}()

	// read chat messages
	go func() {

		defer func() {
			if r := recover(); r != nil {
				zlog.Error(fmt.Sprintf("kafka chat server read goroutine panic: %v", r))
			}
		}()

		for {
			kafkaMessage, err := kafka.KafkaService.Reader.ReadMessage(ctx)
			if err != nil {
				zlog.Error(err.Error())
			}
			zlog.Info(fmt.Sprintf("topic=%s, partition=%d, offset=%d, key=%s, value=%s", kafkaMessage.Topic, kafkaMessage.Partition, kafkaMessage.Offset, kafkaMessage.Key, kafkaMessage.Value))

			data := kafkaMessage.Value
			var msg request.ChatMessageRequest
			if err := json.Unmarshal(data, &msg); err != nil {
				zlog.Error(err.Error())
			}

			if msg.Type == enum.MessageTypeText {
				message := model.Message{
					Uuid:       fmt.Sprintf("M%s", random.GetRandomStringWithDate(11)),
					SessionId:  msg.SessionId,
					Type:       msg.Type,
					SendId:     msg.SendId,
					SendName:   msg.SendName,
					SendAvatar: msg.SendAvatar,
					ReceiveId:  msg.ReceiveId,
					Content:    msg.Content,
					Url:        "",
					FileType:   "",
					FileName:   "",
					FileSize:   "0B",
					Status:     enum.MessageStatusUnsent,
					CreatedAt:  time.Now(),
					AVdata:     "",
				}
				message.SendAvatar = NormalizePath(message.SendAvatar)
				if res := dao.GormDB.Create(&message); res.Error != nil {
					zlog.Error("db save message error: " + res.Error.Error())
				}

				if message.ReceiveId[0] == 'U' {
					messageResp := response.GetMessageListResponse{
						SendId:     message.SendId,
						SendName:   message.SendName,
						SendAvatar: msg.SendAvatar,
						ReceiveId:  message.ReceiveId,
						Type:       message.Type,
						Content:    message.Content,
						Url:        message.Url,
						FileType:   message.FileType,
						FileName:   message.FileName,
						FileSize:   message.FileSize,
						CreatedAt:  message.CreatedAt.Format("2006-01-02 15:04:05"),
					}
					messageJson, err := json.Marshal(messageResp)
					if err != nil {
						zlog.Error(err.Error())
					}
					var messageBack = &MessageBack{
						Message: messageJson,
						Uuid:    message.Uuid,
					}

					s.Mutex.Lock()
					if receiveClient, ok := s.Clients[message.ReceiveId]; ok {
						receiveClient.SendBack <- messageBack
					}
					sendClient := s.Clients[message.SendId]
					sendClient.SendBack <- messageBack
					s.Mutex.Unlock()

					// redis
					var respString string
					respString, err = RedisDB.GetKeyNIE("message_list_" + message.SendId + "_" + message.ReceiveId)
					if err == nil {
						var messageList []response.GetMessageListResponse
						if err := json.Unmarshal([]byte(respString), &messageList); err != nil {
							zlog.Error(err.Error())
						}
						messageList = append(messageList, messageResp)
						msgList, err := json.Marshal(messageList)
						if err != nil {
							zlog.Error(err.Error())
						}
						if err := RedisDB.SetKeyEx("message_list_"+message.SendId+"_"+message.ReceiveId, string(msgList), time.Minute*constants.REDIS_TIMEOUT); err != nil {
							zlog.Error(err.Error())
						}
					} else {
						if !errors.Is(err, redis.Nil) {
							zlog.Error(err.Error())
						}
					}

				} else if message.ReceiveId[0] == 'G' {
					messageResp := response.GetGroupMessageListResponse{
						SendId:     message.SendId,
						SendName:   message.SendName,
						SendAvatar: msg.SendAvatar,
						ReceiveId:  message.ReceiveId,
						Type:       message.Type,
						Content:    message.Content,
						Url:        message.Url,
						FileType:   message.FileType,
						FileName:   message.FileName,
						FileSize:   message.FileSize,
						CreatedAt:  message.CreatedAt.Format("2006-01-02 15:04:05"),
					}
					messageJson, err := json.Marshal(messageResp)
					if err != nil {
						zlog.Error(err.Error())
					}
					var messageBack = &MessageBack{
						Message: messageJson,
						Uuid:    message.Uuid,
					}

					var group model.GroupInfo
					if res := dao.GormDB.Where("uuid = ?", message.ReceiveId).First(&group); res.Error != nil {
						zlog.Error(res.Error.Error())
					}
					var members []string
					if err := json.Unmarshal(group.Members, &members); err != nil {
						zlog.Error(err.Error())
					}

					s.Mutex.Lock()
					for _, memberId := range members {
						if memberId != message.SendId {
							if receiveClient, ok := s.Clients[memberId]; ok {
								receiveClient.SendBack <- messageBack
							}
						} else {
							sendClient := s.Clients[message.SendId]
							sendClient.SendBack <- messageBack
						}
					}
					s.Mutex.Unlock()

					// redis
					var respString string
					respString, err = RedisDB.GetKeyNIE("group_message_list_" + message.ReceiveId)
					if err == nil {
						var groupMessageList []response.GetGroupMessageListResponse
						if err := json.Unmarshal([]byte(respString), &groupMessageList); err != nil {
							zlog.Error(err.Error())
						}
						groupMessageList = append(groupMessageList, messageResp)
						msgList, err := json.Marshal(groupMessageList)
						if err != nil {
							zlog.Error(err.Error())
						}
						if err := RedisDB.SetKeyEx("group_message_list_"+message.ReceiveId, string(msgList), time.Minute*constants.REDIS_TIMEOUT); err != nil {
							zlog.Error(err.Error())
						}
					} else {
						if !errors.Is(err, redis.Nil) {
							zlog.Error(err.Error())
						}
					}

				}
			} else if msg.Type == enum.MessageTypeFile {
				message := model.Message{
					Uuid:       fmt.Sprintf("M%s", random.GetRandomStringWithDate(11)),
					SessionId:  msg.SessionId,
					Type:       msg.Type,
					SendId:     msg.SendId,
					SendName:   msg.SendName,
					SendAvatar: msg.SendAvatar,
					ReceiveId:  msg.ReceiveId,
					Content:    "",
					Url:        msg.Url,
					FileType:   msg.FileType,
					FileName:   msg.FileName,
					FileSize:   msg.FileSize,
					Status:     enum.MessageStatusUnsent,
					CreatedAt:  time.Now(),
					AVdata:     "",
				}
				message.SendAvatar = NormalizePath(message.SendAvatar)
				if res := dao.GormDB.Create(&message); res.Error != nil {
					zlog.Error("db save message error: " + res.Error.Error())
				}

				if message.ReceiveId[0] == 'U' {
					messageResp := response.GetMessageListResponse{
						SendId:     message.SendId,
						SendName:   message.SendName,
						SendAvatar: msg.SendAvatar,
						ReceiveId:  message.ReceiveId,
						Type:       message.Type,
						Content:    message.Content,
						Url:        message.Url,
						FileType:   message.FileType,
						FileName:   message.FileName,
						FileSize:   message.FileSize,
						CreatedAt:  message.CreatedAt.Format("2006-01-02 15:04:05"),
					}
					messageJson, err := json.Marshal(messageResp)
					if err != nil {
						zlog.Error(err.Error())
					}
					var messageBack = &MessageBack{
						Message: messageJson,
						Uuid:    message.Uuid,
					}

					s.Mutex.Lock()
					if receiveClient, ok := s.Clients[message.ReceiveId]; ok {
						receiveClient.SendBack <- messageBack
					}
					sendClient := s.Clients[message.SendId]
					sendClient.SendBack <- messageBack
					s.Mutex.Unlock()

					// redis
					if respString, err := RedisDB.GetKeyNIE("message_list_" + message.SendId + "_" + message.ReceiveId); err == nil {
						var messageList []response.GetMessageListResponse
						if err := json.Unmarshal([]byte(respString), &messageList); err != nil {
							zlog.Error(err.Error())
						}
						messageList = append(messageList, messageResp)
						msgList, err := json.Marshal(messageList)
						if err != nil {
							zlog.Error(err.Error())
						}
						if err := RedisDB.SetKeyEx("message_list_"+message.SendId+"_"+message.ReceiveId, string(msgList), time.Minute*constants.REDIS_TIMEOUT); err != nil {
							zlog.Error(err.Error())
						}
					} else {
						if !errors.Is(err, redis.Nil) {
							zlog.Error(err.Error())
						}
					}

				} else if message.ReceiveId[0] == 'G' {
					messageResp := response.GetGroupMessageListResponse{
						SendId:     message.SendId,
						SendName:   message.SendName,
						SendAvatar: msg.SendAvatar,
						ReceiveId:  message.ReceiveId,
						Type:       message.Type,
						Content:    message.Content,
						Url:        message.Url,
						FileType:   message.FileType,
						FileName:   message.FileName,
						FileSize:   message.FileSize,
						CreatedAt:  message.CreatedAt.Format("2006-01-02 15:04:05"),
					}
					messageJson, err := json.Marshal(messageResp)
					if err != nil {
						zlog.Error(err.Error())
					}
					var messageBack = &MessageBack{
						Message: messageJson,
						Uuid:    message.Uuid,
					}

					var group model.GroupInfo
					if res := dao.GormDB.Where("uuid = ?", message.ReceiveId).First(&group); res.Error != nil {
						zlog.Error(res.Error.Error())
					}
					var members []string
					if err := json.Unmarshal(group.Members, &members); err != nil {
						zlog.Error(err.Error())
					}

					s.Mutex.Lock()
					for _, memberId := range members {
						if memberId != message.SendId {
							if receiveClient, ok := s.Clients[memberId]; ok {
								receiveClient.SendBack <- messageBack
							}
						} else {
							sendClient := s.Clients[message.SendId]
							sendClient.SendBack <- messageBack
						}
					}
					s.Mutex.Unlock()

					// redis
					var respString string
					respString, err = RedisDB.GetKeyNIE("group_message_list_" + message.ReceiveId)
					if err == nil {
						var groupMessageList []response.GetGroupMessageListResponse
						if err := json.Unmarshal([]byte(respString), &groupMessageList); err != nil {
							zlog.Error(err.Error())
						}
						groupMessageList = append(groupMessageList, messageResp)
						msgList, err := json.Marshal(groupMessageList)
						if err != nil {
							zlog.Error(err.Error())
						}
						if err := RedisDB.SetKeyEx("group_message_list_"+message.ReceiveId, string(msgList), time.Minute*constants.REDIS_TIMEOUT); err != nil {
							zlog.Error(err.Error())
						}
					} else {
						if !errors.Is(err, redis.Nil) {
							zlog.Error(err.Error())
						}
					}

				}

			} else if msg.Type == enum.MessageTypeAudioOrVideoCall {
				var avData request.AVData
				if err := json.Unmarshal([]byte(msg.AvData), &avData); err != nil {
					zlog.Error(err.Error())
				}

				message := model.Message{
					Uuid:       fmt.Sprintf("M%s", random.GetRandomStringWithDate(11)),
					SessionId:  msg.SessionId,
					Type:       msg.Type,
					SendId:     msg.SendId,
					SendName:   msg.SendName,
					SendAvatar: msg.SendAvatar,
					ReceiveId:  msg.ReceiveId,
					Content:    "",
					Url:        "",
					FileType:   "",
					FileName:   "",
					FileSize:   "0B",
					Status:     enum.MessageStatusUnsent,
					CreatedAt:  time.Now(),
					AVdata:     msg.AvData,
				}
				if avData.MessageId == "PROXY" && (avData.Type == "start_call" || avData.Type == "receive_call" || avData.Type == "reject_call") {
					message.SendAvatar = NormalizePath(message.SendAvatar)
					if res := dao.GormDB.Create(&message); res.Error != nil {
						zlog.Error(res.Error.Error())
					}
				}

				if message.ReceiveId[0] == 'U' {
					messageResp := response.AVmessageResponse{
						SendId:     message.SendId,
						SendName:   message.SendName,
						SendAvatar: msg.SendAvatar,
						ReceiveId:  message.ReceiveId,
						Type:       message.Type,
						Content:    message.Content,
						Url:        message.Url,
						FileType:   message.FileType,
						FileName:   message.FileName,
						FileSize:   message.FileSize,
						AVdata:     msg.AvData,
						CreatedAt:  message.CreatedAt.Format("2006-01-02 15:04:05"),
					}
					messageJson, err := json.Marshal(messageResp)
					if err != nil {
						zlog.Error(err.Error())
					}
					var messageBack = &MessageBack{
						Message: messageJson,
						Uuid:    message.Uuid,
					}

					s.Mutex.Lock()
					if receiveClient, ok := s.Clients[message.ReceiveId]; ok {
						receiveClient.SendBack <- messageBack
					}
					sendClient := s.Clients[message.SendId]
					sendClient.SendBack <- messageBack
					s.Mutex.Unlock()

				}
			}
		}
	}()

	// login and logout messages
	for {
		select {
		case client := <-s.Login:
			{
				s.Mutex.Lock()
				s.Clients[client.Uuid] = client
				s.Mutex.Unlock()
				zlog.Debug(fmt.Sprintf("user %s login", client.Uuid))
				err := client.Conn.WriteMessage(websocket.TextMessage, []byte("welcome to Yuan Chat"))
				if err != nil {
					zlog.Error("ws write welcome message error: " + err.Error())
				}
			}
		case client := <-s.Logout:
			{
				s.Mutex.Lock()
				delete(s.Clients, client.Uuid)
				s.Mutex.Unlock()
				zlog.Debug(fmt.Sprintf("user %s logout", client.Uuid))
				err := client.Conn.WriteMessage(websocket.TextMessage, []byte("goodbye from Yuan Chat"))
				if err != nil {
					zlog.Error("ws write goodbye message error: " + err.Error())
				}
			}
		}
	}
}

func (s *KafkaServer) Close() {
	close(s.Login)
	close(s.Logout)
}

func (s *KafkaServer) SendClientToLogin(client *Client) {
	s.Mutex.Lock()
	s.Login <- client
	s.Mutex.Unlock()
}

func (s *KafkaServer) SendClientToLogout(client *Client) {
	s.Mutex.Lock()
	s.Logout <- client
	s.Mutex.Unlock()
}

func (s *KafkaServer) RemoveClient(client *Client) {
	s.Mutex.Lock()
	delete(s.Clients, client.Uuid)
	s.Mutex.Unlock()
}
