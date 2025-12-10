package v1

import (
	"yuan_chat/internal/dto/request"
	"yuan_chat/internal/service/chat"
	"yuan_chat/pkg/constants"
	"yuan_chat/pkg/zlog"

	"github.com/gin-gonic/gin"
)

func WsLogin(c *gin.Context) {
	clientId := c.Query("client_id")
	if clientId == "" {
		zlog.Error("ws login missing client_id")
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	chat.ClientLogin(c, clientId)
}

func WsLogout(c *gin.Context) {
	var req request.WsLogoutRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message := chat.ClientLogout(req.OwnerId)
	JsonBack(c, ret, message, nil)
}
