package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
	"yuan_chat/internal/config"
	"yuan_chat/internal/dao"
	"yuan_chat/internal/dto/request"
	"yuan_chat/internal/dto/response"
	"yuan_chat/internal/model"
	RedisDB "yuan_chat/internal/service/redis"
	"yuan_chat/pkg/constants"
	"yuan_chat/pkg/zlog"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
)

type messageService struct{}

var MessageService = &messageService{}

func (s *messageService) GetMessageList(req request.GetMessageListRequest) (int, string, []response.GetMessageListResponse) {
	respString, err := RedisDB.GetKeyNIE("message_list_" + req.User1Id + "_" + req.User2Id)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			var messages []model.Message
			if res := dao.GormDB.Where("(send_id = ? AND receive_id = ?) OR (send_id = ? AND receive_id = ?)", req.User1Id, req.User2Id, req.User2Id, req.User1Id).Order("created_at asc").Find(&messages); res.Error != nil {
				zlog.Error(res.Error.Error())
				return -1, "system error", nil
			}

			var messageList []response.GetMessageListResponse
			for _, msg := range messages {
				messageList = append(messageList, response.GetMessageListResponse{
					SendId:     msg.SendId,
					SendName:   msg.SendName,
					SendAvatar: msg.SendAvatar,
					ReceiveId:  msg.ReceiveId,
					Type:       msg.Type,
					Content:    msg.Content,
					Url:        msg.Url,
					FileType:   msg.FileType,
					FileName:   msg.FileName,
					FileSize:   msg.FileSize,
					CreatedAt:  msg.CreatedAt.Format("2006-01-15 15:30:05"),
				})
			}

			respString, err := json.Marshal(messageList)
			if err != nil {
				zlog.Error(err.Error())
			}
			if err := RedisDB.SetKeyEx("message_list_"+req.User1Id+"_"+req.User2Id, string(respString), time.Minute*constants.REDIS_TIMEOUT); err != nil {
				zlog.Error(err.Error())
			}

			return 0, "successfully got message list", messageList
		} else {
			zlog.Error(err.Error())
			return -1, "system error", nil
		}
	}

	var messageList []response.GetMessageListResponse
	if err := json.Unmarshal([]byte(respString), &messageList); err != nil {
		zlog.Error(err.Error())
		return -1, "system error", nil
	}
	return 0, "successfully got message list", messageList
}

func (s *messageService) GetGroupMessageList(req request.GetGroupMessageListRequest) (int, string, []response.GetGroupMessageListResponse) {
	respString, err := RedisDB.GetKeyNIE("group_message_list_" + req.GroupId)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			var messages []model.Message
			if res := dao.GormDB.Where("receive_id = ?", req.GroupId).Order("created_at asc").Find(&messages); res.Error != nil {
				zlog.Error(res.Error.Error())
				return -1, "system error", nil
			}

			var groupMessageList []response.GetGroupMessageListResponse
			for _, msg := range messages {
				groupMessageList = append(groupMessageList, response.GetGroupMessageListResponse{
					SendId:     msg.SendId,
					SendName:   msg.SendName,
					SendAvatar: msg.SendAvatar,
					Type:       msg.Type,
					Content:    msg.Content,
					Url:        msg.Url,
					FileType:   msg.FileType,
					FileName:   msg.FileName,
					FileSize:   msg.FileSize,
					CreatedAt:  msg.CreatedAt.Format("2006-01-15 15:30:05"),
				})
			}

			respString, err := json.Marshal(groupMessageList)
			if err != nil {
				zlog.Error(err.Error())
			}
			if err := RedisDB.SetKeyEx("group_message_list_"+req.GroupId, string(respString), time.Minute*constants.REDIS_TIMEOUT); err != nil {
				zlog.Error(err.Error())
			}

			return 0, "successfully got group message list", groupMessageList
		} else {
			zlog.Error(err.Error())
			return -1, "system error", nil
		}
	}

	var groupMessageList []response.GetGroupMessageListResponse
	if err := json.Unmarshal([]byte(respString), &groupMessageList); err != nil {
		zlog.Error(err.Error())
		return -1, "system error", nil
	}
	return 0, "successfully got group message list", groupMessageList
}

func (s *messageService) UploadAvatar(c *gin.Context) (int, string) {
	if err := c.Request.ParseMultipartForm(constants.FILEMAXSIZE); err != nil {
		zlog.Error(err.Error())
		return -1, constants.SYSTEM_ERROR
	}
	mf := c.Request.MultipartForm
	for key := range mf.File {
		file, fileHeader, err := c.Request.FormFile(key)
		if err != nil {
			zlog.Error(err.Error())
			return -1, constants.SYSTEM_ERROR
		}
		defer file.Close()

		zlog.Info(fmt.Sprintf("Received file: %s, size: %d", fileHeader.Filename, fileHeader.Size))
		ext := filepath.Ext(fileHeader.Filename)
		zlog.Info("File extension: " + ext)

		localFilePath := config.GetConfig().StaticSrcConfig.StaticAvatarPath + "/" + fileHeader.Filename
		out, err := os.Create(localFilePath)
		if err != nil {
			zlog.Error(err.Error())
			return -1, constants.SYSTEM_ERROR
		}
		defer out.Close()

		if _, err := io.Copy(out, file); err != nil {
			zlog.Error(err.Error())
			return -1, constants.SYSTEM_ERROR
		}

		zlog.Info("File saved to: " + localFilePath)
	}

	return 0, "uploaded avatar successfully"
}

func (s *messageService) UploadFile(c *gin.Context) (int, string) {
	if err := c.Request.ParseMultipartForm(constants.FILEMAXSIZE); err != nil {
		zlog.Error(err.Error())
		return -1, constants.SYSTEM_ERROR
	}

	mf := c.Request.MultipartForm
	for key := range mf.File {
		file, fileHeader, err := c.Request.FormFile(key)
		if err != nil {
			zlog.Error(err.Error())
			return -1, constants.SYSTEM_ERROR
		}
		defer file.Close()

		zlog.Info(fmt.Sprintf("Received file: %s, size: %d", fileHeader.Filename, fileHeader.Size))
		ext := filepath.Ext(fileHeader.Filename)
		zlog.Info("File extension: " + ext)

		localFilePath := config.GetConfig().StaticSrcConfig.StaticFilePath + "/" + fileHeader.Filename
		out, err := os.Create(localFilePath)
		if err != nil {
			zlog.Error(err.Error())
			return -1, constants.SYSTEM_ERROR
		}
		defer out.Close()

		if _, err := io.Copy(out, file); err != nil {
			zlog.Error(err.Error())
			return -1, constants.SYSTEM_ERROR
		}

		zlog.Info("File saved to: " + localFilePath)
	}

	return 0, "uploaded file successfully"
}
