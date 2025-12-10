package v1

import (
	"yuan_chat/internal/dto/request"
	"yuan_chat/pkg/constants"
	"yuan_chat/pkg/zlog"

	"yuan_chat/internal/service"

	"github.com/gin-gonic/gin"
)

func GetMessageList(c *gin.Context) {
	var req request.GetMessageListRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message, messageList := service.MessageService.GetMessageList(req)
	JsonBack(c, ret, message, messageList)
}

func GetGroupMessageList(c *gin.Context) {
	var req request.GetGroupMessageListRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message, groupMessageList := service.MessageService.GetGroupMessageList(req)
	JsonBack(c, ret, message, groupMessageList)
}

func UploadAvatar(c *gin.Context) {
	ret, message := service.MessageService.UploadAvatar(c)
	JsonBack(c, ret, message, nil)
}

func UploadFile(c *gin.Context) {
	ret, message := service.MessageService.UploadFile(c)
	JsonBack(c, ret, message, nil)
}
