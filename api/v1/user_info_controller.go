package v1

import (
	"yuan_chat/internal/dto/request"
	"yuan_chat/internal/service"
	"yuan_chat/pkg/constants"
	"yuan_chat/pkg/zlog"

	"github.com/gin-gonic/gin"
)

func Register(c *gin.Context) {
	var req request.RegisterRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message, userInfo := service.UserInfoService.Register(req)
	JsonBack(c, ret, message, userInfo)
}

func Login(c *gin.Context) {
	var req request.LoginRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message, userInfo := service.UserInfoService.Login(req)
	JsonBack(c, ret, message, userInfo)
}

func SendSmsCode(c *gin.Context) {
	var req request.SendSmsCodeRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message := service.UserInfoService.SendSmsCode(req)
	JsonBack(c, ret, message, nil)
}

func SmsLogin(c *gin.Context) {
	var req request.SmsLoginRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message, userInfo := service.UserInfoService.SmsLogin(req)
	JsonBack(c, ret, message, userInfo)
}

func UpdateUserInfo(c *gin.Context) {
	var req request.UpdateUserInfoRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message := service.UserInfoService.UpdateUserInfo(req)
	JsonBack(c, ret, message, nil)
}

func GetUserInfo(c *gin.Context) {
	var req request.GetUserInfoRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message, userInfo := service.UserInfoService.GetUserInfo(req)
	JsonBack(c, ret, message, userInfo)
}

// ------------- Admin -------------

func GetUserInfoList(c *gin.Context) {
	var req request.GetUserInfoListRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message, userInfoList := service.UserInfoService.GetUserInfoList(req)
	JsonBack(c, ret, message, userInfoList)
}

func AbleUsers(c *gin.Context) {
	var req request.AbleUsersRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message := service.UserInfoService.AbleUsers(req)
	JsonBack(c, ret, message, nil)
}

func DisableUsers(c *gin.Context) {
	var req request.AbleUsersRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message := service.UserInfoService.DisableUsers(req)
	JsonBack(c, ret, message, nil)
}

func DeleteUsers(c *gin.Context) {
	var req request.AbleUsersRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message := service.UserInfoService.DeleteUsers(req)
	JsonBack(c, ret, message, nil)
}

func SetAdmin(c *gin.Context) {
	var req request.AbleUsersRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message := service.UserInfoService.SetAdmin(req)
	JsonBack(c, ret, message, nil)
}
