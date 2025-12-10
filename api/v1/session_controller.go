package v1

import (
	"yuan_chat/internal/dto/request"
	"yuan_chat/internal/service"
	"yuan_chat/pkg/constants"
	"yuan_chat/pkg/zlog"

	"github.com/gin-gonic/gin"
)

func GetUserSessionList(c *gin.Context) {
	var req request.GetSessionListRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message, sessionList := service.SessionService.GetUserSessionList(req)
	JsonBack(c, ret, message, sessionList)
}

func GetGroupSessionList(c *gin.Context) {
	var req request.GetSessionListRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message, sessionList := service.SessionService.GetGroupSessionList(req)
	JsonBack(c, ret, message, sessionList)
}

func CheckOpenSessionAllowed(c *gin.Context) {
	var req request.OpenSessionRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message, isAllowed := service.SessionService.CheckOpenSessionAllowed(req)
	JsonBack(c, ret, message, isAllowed)
}

func OpenSession(c *gin.Context) {
	var req request.OpenSessionRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message, sessionId := service.SessionService.OpenSession(req)
	JsonBack(c, ret, message, sessionId)
}

func DeleteSession(c *gin.Context) {
	var req request.DeleteSessionRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message := service.SessionService.DeleteSession(req)
	JsonBack(c, ret, message, nil)
}
