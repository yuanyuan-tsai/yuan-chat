package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
	"yuan_chat/internal/dao"
	"yuan_chat/internal/dto/request"
	"yuan_chat/internal/dto/response"
	"yuan_chat/internal/model"
	RedisDB "yuan_chat/internal/service/redis"
	"yuan_chat/pkg/constants"
	"yuan_chat/pkg/enum"
	"yuan_chat/pkg/util/random"
	"yuan_chat/pkg/zlog"

	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
)

type sessionService struct{}

var SessionService = new(sessionService)

func (s *sessionService) GetUserSessionList(req request.GetSessionListRequest) (int, string, []response.GetUserSessionListResponse) {
	respString, err := RedisDB.GetKeyNIE("user_session_list_" + req.OwnerId)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			var sessions []model.Session
			res := dao.GormDB.Where("send_id = ?", req.OwnerId).Find(&sessions)
			if res.Error != nil {
				zlog.Error(res.Error.Error())
				return -1, constants.SYSTEM_ERROR, nil
			}
			if res.RowsAffected == 0 {
				zlog.Info("no sessions created")
				return 0, "no sessions created", []response.GetUserSessionListResponse{}
			}

			var sessionList []response.GetUserSessionListResponse
			for _, session := range sessions {
				if session.ReceiveId[0] == 'U' {
					sessionList = append(sessionList, response.GetUserSessionListResponse{
						SessionId: session.Uuid,
						Avatar:    session.Avatar,
						UserId:    session.ReceiveId,
						UserName:  session.ReceiveName,
					})
				}
			}

			respString, err := json.Marshal(sessionList)
			if err != nil {
				zlog.Error(err.Error())
			}
			if err := RedisDB.SetKeyEx("user_session_list_"+req.OwnerId, string(respString), time.Minute*constants.REDIS_TIMEOUT); err != nil {
				zlog.Error(err.Error())
			}

			return 0, "successfully got user session list", sessionList
		} else {
			zlog.Error(err.Error())
			return -1, constants.SYSTEM_ERROR, nil
		}
	}

	var sessionList []response.GetUserSessionListResponse
	if err := json.Unmarshal([]byte(respString), &sessionList); err != nil {
		zlog.Error(err.Error())
	}
	return 0, "successfully got user session list", nil
}

func (s *sessionService) GetGroupSessionList(req request.GetSessionListRequest) (int, string, []response.GetGroupSessionListResponse) {
	respString, err := RedisDB.GetKeyNIE("group_session_list_" + req.OwnerId)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			var sessions []model.Session
			res := dao.GormDB.Where("send_id = ?", req.OwnerId).Find(&sessions)
			if res.Error != nil {
				zlog.Error(res.Error.Error())
				return -1, constants.SYSTEM_ERROR, nil
			}
			if res.RowsAffected == 0 {
				zlog.Info("no sessions created")
				return 0, "no sessions created", []response.GetGroupSessionListResponse{}
			}

			var sessionList []response.GetGroupSessionListResponse
			for _, session := range sessions {
				if session.ReceiveId[0] == 'G' {
					sessionList = append(sessionList, response.GetGroupSessionListResponse{
						SessionId: session.Uuid,
						Avatar:    session.Avatar,
						GroupId:   session.ReceiveId,
						GroupName: session.ReceiveName,
					})
				}
			}

			respString, err := json.Marshal(sessionList)
			if err != nil {
				zlog.Error(err.Error())
			}
			if err := RedisDB.SetKeyEx("group_session_list_"+req.OwnerId, string(respString), time.Minute*constants.REDIS_TIMEOUT); err != nil {
				zlog.Error(err.Error())
			}

			return 0, "successfully got group session list", sessionList
		} else {
			zlog.Error(err.Error())
			return -1, constants.SYSTEM_ERROR, nil
		}
	}

	var sessionList []response.GetGroupSessionListResponse
	if err := json.Unmarshal([]byte(respString), &sessionList); err != nil {
		zlog.Error(err.Error())
	}
	return 0, "successfully got group session list", nil
}

func (s *sessionService) CheckOpenSessionAllowed(req request.OpenSessionRequest) (int, string, bool) {
	var contact model.UserContact
	if res := dao.GormDB.Where("user_id = ? AND contact_id = ?", req.SendId, req.ReceiveId).First(&contact); res.Error != nil {
		if errors.Is(res.Error, gorm.ErrRecordNotFound) {
			zlog.Info("contact not found")
			return -2, "contact not found", false
		} else {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR, false
		}
	}

	if contact.Staus == enum.ContactStatusBeBlack {
		return -2, "you are blacklisted by the contact", false
	}
	if contact.Staus == enum.ContactStatusBlack {
		return -2, "the contact is in your blacklist", false
	}

	if req.ReceiveId[0] == 'U' {
		var user model.UserInfo
		if res := dao.GormDB.Where("uuid = ?", req.ReceiveId).First(&user); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR, false
		}
		if user.Status == enum.UserStatusDisable {
			zlog.Info("the user is disabled")
			return -2, "the user is disabled", false
		}
	} else {
		var group model.GroupInfo
		if res := dao.GormDB.Where("uuid = ?", req.ReceiveId).First(&group); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR, false
		}
		if group.Status == enum.GroupStatusDisable {
			zlog.Info("the group is disabled")
			return -2, "the group is disabled", false
		}
	}

	return 0, "successfully checked that open sessions are allowed — session can now be initiated", true
}

func (s *sessionService) CreateSession(req request.CreateSessionRequest) (int, string, string) {
	var session model.Session
	session.Uuid = fmt.Sprintf("S%s", random.GetRandomStringWithDate(11))
	session.SendId = req.SendId
	session.ReceiveId = req.ReceiveId
	session.CreatedAt = time.Now()

	if req.ReceiveId[0] == 'U' {
		var receiveUser model.UserInfo
		if res := dao.GormDB.Where("uuid = ?", req.ReceiveId).First(&receiveUser); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR, ""
		}

		if receiveUser.Status == enum.UserStatusDisable {
			zlog.Info("the user is disabled")
			return -2, "the user is disabled", ""
		} else {
			session.ReceiveName = receiveUser.Nickname
			session.Avatar = receiveUser.Avatar
		}
	} else {
		var receiveGroup model.GroupInfo
		if res := dao.GormDB.Where("uuid = ?", req.ReceiveId).First(&receiveGroup); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR, ""
		}

		if receiveGroup.Status == enum.GroupStatusDisable {
			zlog.Error("group is disabled")
			return -2, "group is disabled", ""
		} else {
			session.ReceiveName = receiveGroup.Name
			session.Avatar = receiveGroup.Avatar
		}
	}

	if res := dao.GormDB.Create(&session); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR, ""
	}

	if err := RedisDB.DeleteKeysWithPattern("group_session_list_" + req.SendId); err != nil {
		zlog.Error(err.Error())
	}
	if err := RedisDB.DeleteKeysWithPattern("user_session_list_" + req.SendId); err != nil {
		zlog.Error(err.Error())
	}

	return 0, "successfully created session", session.Uuid
}

func (s *sessionService) OpenSession(req request.OpenSessionRequest) (int, string, string) {
	respString, err := RedisDB.GetKeyWithPrefixNIE("session_" + req.SendId + "_" + req.ReceiveId)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			// cache miss — try DB
			var session model.Session
			if res := dao.GormDB.Where("send_id = ? AND receive_id = ?", req.SendId, req.ReceiveId).First(&session); res.Error != nil {
				if errors.Is(res.Error, gorm.ErrRecordNotFound) {
					zlog.Info("session not found, creating new session")
					createReq := request.CreateSessionRequest(req)
					code, msg, uuid := s.CreateSession(createReq)
					if code != 0 {
						return code, msg, ""
					}

					if res := dao.GormDB.Where("uuid = ?", uuid).First(&session); res.Error != nil {
						zlog.Error(res.Error.Error())
						return -1, constants.SYSTEM_ERROR, ""
					}
				} else {
					zlog.Error(res.Error.Error())
					return -1, constants.SYSTEM_ERROR, ""
				}
			}

			rspString, err := json.Marshal(session)
			if err != nil {
				zlog.Error(err.Error())
			} else {
				if err := RedisDB.SetKeyEx("session_"+req.SendId+"_"+req.ReceiveId+"_"+session.Uuid, string(rspString), time.Minute*constants.REDIS_TIMEOUT); err != nil {
					zlog.Error(err.Error())
				}
			}

			return 0, "successfully opened session", session.Uuid
		}

		zlog.Error(err.Error())
		return -1, constants.SYSTEM_ERROR, ""
	}

	var session model.Session
	if err := json.Unmarshal([]byte(respString), &session); err != nil {
		zlog.Error(err.Error())
	}

	return 0, "successfully opened session", session.Uuid
}

func (s *sessionService) DeleteSession(req request.DeleteSessionRequest) (int, string) {
	var session model.Session
	if res := dao.GormDB.Where("uuid = ?", req.SessionId).Find(&session); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}
	if session.Uuid == "" {
		return -2, "session not found"
	}

	session.DeletedAt.Valid = true
	session.DeletedAt.Time = time.Now()
	if res := dao.GormDB.Save(&session); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}

	if err := RedisDB.DeleteKeysWithPattern("group_session_list_" + req.OwnerId); err != nil {
		zlog.Error(err.Error())
	}
	if err := RedisDB.DeleteKeysWithPattern("user_session_list_" + req.OwnerId); err != nil {
		zlog.Error(err.Error())
	}

	return 0, "successfully deleted session"
}
