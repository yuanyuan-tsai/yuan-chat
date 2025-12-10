package v1

import (
	"yuan_chat/internal/dto/request"
	"yuan_chat/internal/service"
	"yuan_chat/pkg/constants"
	"yuan_chat/pkg/zlog"

	"github.com/gin-gonic/gin"
)

func GetUserContactList(c *gin.Context) {
	var req request.GetContactListRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message, contactList := service.UserContactService.GetUserContactList(req)
	JsonBack(c, ret, message, contactList)
}

func GetGroupContactList(c *gin.Context) {
	var req request.GetContactListRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message, contactList := service.UserContactService.GetGroupContactList(req)
	JsonBack(c, ret, message, contactList)
}

func GetApplyList(c *gin.Context) {
	var req request.GetContactListRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message, applyList := service.UserContactService.GetApplyList(req)
	JsonBack(c, ret, message, applyList)
}

func GetGroupApplyList(c *gin.Context) {
	var req request.GetContactListRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message, applyList := service.UserContactService.GetGroupApplyList(req)
	JsonBack(c, ret, message, applyList)
}

func GetContact(c *gin.Context) {
	var req request.GetContactRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message, contactInfo := service.UserContactService.GetContact(req)
	JsonBack(c, ret, message, contactInfo)
}

func ApplyContact(c *gin.Context) {
	var req request.ApplyContactRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message := service.UserContactService.ApplyContact(req)
	JsonBack(c, ret, message, nil)
}

func PassContactApply(c *gin.Context) {
	var req request.PassContactApplyRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message := service.UserContactService.PassContactApply(req)
	JsonBack(c, ret, message, nil)
}

func RefuseContactApply(c *gin.Context) {
	var req request.RefuseContactApplyRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message := service.UserContactService.RefuseContactApply(req)
	JsonBack(c, ret, message, nil)
}

func BlackContactApply(c *gin.Context) {
	var req request.BlackContactApplyRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message := service.UserContactService.BlackContactApply(req)
	JsonBack(c, ret, message, nil)
}

func DeleteContact(c *gin.Context) {
	var req request.DeleteContactRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message := service.UserContactService.DeleteContact(req)
	JsonBack(c, ret, message, nil)
}

func BlackContact(c *gin.Context) {
	var req request.BlackContactRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message := service.UserContactService.BlackContact(req)
	JsonBack(c, ret, message, nil)
}

func CancelBlackContact(c *gin.Context) {
	var req request.BlackContactRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message := service.UserContactService.CancelBlackContact(req)
	JsonBack(c, ret, message, nil)
}
