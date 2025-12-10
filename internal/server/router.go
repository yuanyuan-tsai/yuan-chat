package server

import (
	"yuan_chat/internal/config"

	v1 "yuan_chat/api/v1"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

var GE *gin.Engine

func init() {
	GE = gin.Default()

	// CORS Configuration
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowAllOrigins = true
	corsConfig.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	corsConfig.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	GE.Use(cors.New(corsConfig))

	GE.Static("/static/avatar", config.GetConfig().StaticSrcConfig.StaticAvatarPath)
	GE.Static("/static/files", config.GetConfig().StaticSrcConfig.StaticFilePath)

	GE.POST("/register", v1.Register)
	GE.POST("/login", v1.Login)
	GE.GET("/wsLogin", v1.WsLogin)

	authGroup := GE.Group("/auth")
	{
		authGroup.GET("/google/login", v1.GoogleLogin)
		authGroup.GET("/google/callback", v1.GoogleCallback)
	}

	userGroup := GE.Group("/user")
	{
		userGroup.POST("/sendSmsCode", v1.SendSmsCode)
		userGroup.POST("/smsLogin", v1.SmsLogin)

		userGroup.POST("/updateUserInfo", v1.UpdateUserInfo)
		userGroup.POST("/getUserInfo", v1.GetUserInfo)

		userGroup.POST("/wsLogout", v1.WsLogout)

		// admin
		userGroup.POST("/getUserInfoList", v1.GetUserInfoList)
		userGroup.POST("/ableUsers", v1.AbleUsers)
		userGroup.POST("/disableUsers", v1.DisableUsers)
		userGroup.POST("/deleteUsers", v1.DeleteUsers)
		userGroup.POST("/setAdmin", v1.SetAdmin)
	}

	groupGroup := GE.Group("/group")
	{
		groupGroup.POST("/getGroupInfo", v1.GetGroupInfo)
		groupGroup.POST("/getGroupMemberList", v1.GetGroupMemberList)
		groupGroup.POST("/createGroup", v1.CreateGroup)
		groupGroup.POST("/checkGroupAddMode", v1.CheckGroupAddMode)
		groupGroup.POST("/enterGroupDirectly", v1.EnterGroupDiretly)
		groupGroup.POST("/updateGroupInfo", v1.UpdateGroupInfo)
		groupGroup.POST("/removeGroupMembers", v1.RemoveGroupMembers)
		groupGroup.POST("/leaveGroup", v1.LeaveGroup)
		groupGroup.POST("/dismissGroup", v1.DismissGroup)
		groupGroup.POST("/loadMyGroup", v1.LoadMyGroup)

		// admin
		groupGroup.POST("/getGroupInfoList", v1.GetGroupInfoList)
		groupGroup.POST("/setGroupsStatus", v1.SetGroupsStatus)
		groupGroup.POST("/deleteGroups", v1.DeleteGroups)
	}

	contactGroup := GE.Group("/contact")
	{
		contactGroup.POST("/getUserContactList", v1.GetUserContactList)
		contactGroup.POST("/getGroupContactList", v1.GetGroupContactList)

		contactGroup.POST("/getApplyList", v1.GetApplyList)
		contactGroup.POST("/getGroupApplyList", v1.GetGroupApplyList)

		contactGroup.POST("/getContact", v1.GetContact)
		contactGroup.POST("/applyContact", v1.ApplyContact)
		contactGroup.POST("/passContactApply", v1.PassContactApply)
		contactGroup.POST("/refuseContactApply", v1.RefuseContactApply)
		contactGroup.POST("/blackContactApply", v1.BlackContactApply)
		contactGroup.POST("/deleteContact", v1.DeleteContact)
		contactGroup.POST("/blackContact", v1.BlackContact)
		contactGroup.POST("/cancelBlackContact", v1.CancelBlackContact)
	}

	sessionGroup := GE.Group("/session")
	{
		sessionGroup.POST("/getUserSessionList", v1.GetUserSessionList)
		sessionGroup.POST("/getGroupSessionList", v1.GetGroupSessionList)
		sessionGroup.POST("/checkOpenSessionAllowed", v1.CheckOpenSessionAllowed)
		sessionGroup.POST("/openSession", v1.OpenSession)
		sessionGroup.POST("/deleteSession", v1.DeleteSession)
	}

	messageGroup := GE.Group("/message")
	{
		messageGroup.POST("/getMessageList", v1.GetMessageList)
		messageGroup.POST("/getGroupMessageList", v1.GetGroupMessageList)

		messageGroup.POST("/uploadAvatar", v1.UploadAvatar)
		messageGroup.POST("/uploadFile", v1.UploadFile)
	}

	chatRoomGroup := GE.Group("/chatroom")
	{
		chatRoomGroup.POST("/getCurContactListInChatRoom", v1.GetCurContactListInChatRoom)
	}

}
