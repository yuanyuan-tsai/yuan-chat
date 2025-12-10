package v1

import (
	"yuan_chat/internal/dto/request"
	"yuan_chat/internal/service"
	"yuan_chat/pkg/constants"
	"yuan_chat/pkg/zlog"

	"github.com/gin-gonic/gin"
)

func GetCurContactListInChatRoom(c *gin.Context) {
	var req request.GetCurContactListInChatRoomRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message, contactList := service.ChatRoomService.GetCurContactListInChatRoom(req)
	JsonBack(c, ret, message, contactList)
}
