package chat

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
	"yuan_chat/internal/dao"
	"yuan_chat/internal/dto/request"
	"yuan_chat/internal/dto/response"
	"yuan_chat/internal/model"
	"yuan_chat/pkg/constants"
	"yuan_chat/pkg/enum"
	"yuan_chat/pkg/util/random"
	"yuan_chat/pkg/zlog"

	RedisDB "yuan_chat/internal/service/redis"

	"github.com/go-redis/redis/v8"
	"github.com/gorilla/websocket"
)

type Server struct {
	Clients  map[string]*Client // key: user uuid
	Mutex    *sync.Mutex
	Transmit chan []byte
	Login    chan *Client
	Logout   chan *Client
}

var ChatServer *Server

func init() {
	if ChatServer == nil {
		ChatServer = &Server{
			Clients:  make(map[string]*Client),
			Mutex:    &sync.Mutex{},
			Transmit: make(chan []byte, constants.CHANNEL_SIZE),
			Login:    make(chan *Client, constants.CHANNEL_SIZE),
			Logout:   make(chan *Client, constants.CHANNEL_SIZE),
		}
	}
}

func NormalizePath(path string) string {
	staticIndex := strings.Index(path, "/static/")
	if staticIndex < 0 {
		zlog.Error("path incorrect: " + path)
		return path
	}

	return path[staticIndex:]
}

func (s *Server) Start() {
	defer func() {
		close(s.Transmit)
		close(s.Login)
		close(s.Logout)
	}()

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
		case data := <-s.Transmit:
			{
				var msg = request.ChatMessageRequest{}
				if err := json.Unmarshal(data, &msg); err != nil {
					zlog.Error("ws unmarshal transmit message error: " + err.Error())
				}

				// online : send to receiver through websocket
				// offline: save to database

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
		}
	}
}

func (s *Server) Close() {
	close(s.Transmit)
	close(s.Login)
	close(s.Logout)
}

func (s *Server) SendClientToLogin(c *Client) {
	s.Mutex.Lock()
	s.Login <- c
	s.Mutex.Unlock()
}

func (s *Server) SendClientToLogout(c *Client) {
	s.Mutex.Lock()
	s.Logout <- c
	s.Mutex.Unlock()
}

func (s *Server) SendMessageToTransmit(msg []byte) {
	s.Mutex.Lock()
	s.Transmit <- msg
	s.Mutex.Unlock()
}

func (s *Server) RemoveClient(uuid string) {
	s.Mutex.Lock()
	delete(s.Clients, uuid)
	s.Mutex.Unlock()
}
