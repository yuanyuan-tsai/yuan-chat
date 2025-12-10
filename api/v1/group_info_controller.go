package v1

import (
	"yuan_chat/internal/dto/request"
	"yuan_chat/internal/service"
	"yuan_chat/pkg/constants"
	"yuan_chat/pkg/zlog"

	"github.com/gin-gonic/gin"
)

func GetGroupInfo(c *gin.Context) {
	var req request.GetGroupInfoRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message, groupInfo := service.GroupInfoService.GetGroupInfo(req)
	JsonBack(c, ret, message, groupInfo)
}

func GetGroupMemberList(c *gin.Context) {
	var req request.GetGroupMemberListRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message, groupMemberList := service.GroupInfoService.GetGroupMemberList(req)
	JsonBack(c, ret, message, groupMemberList)
}

func CreateGroup(c *gin.Context) {
	var req request.CreateGroupRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message := service.GroupInfoService.CreateGroup(req)
	JsonBack(c, ret, message, nil)
}

func CheckGroupAddMode(c *gin.Context) {
	var req request.CheckGroupAddModeRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message, addMode := service.GroupInfoService.CheckGroupAddMode(req)
	JsonBack(c, ret, message, addMode)
}

func EnterGroupDiretly(c *gin.Context) {
	var req request.EnterGroupDiretlyRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message := service.GroupInfoService.EnterGroupDiretly(req)
	JsonBack(c, ret, message, nil)
}

func UpdateGroupInfo(c *gin.Context) {
	var req request.UpdateGroupInfoRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message := service.GroupInfoService.UpdateGroupInfo(req)
	JsonBack(c, ret, message, nil)
}

func RemoveGroupMembers(c *gin.Context) {
	var req request.RemoveGroupMembersRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message := service.GroupInfoService.RemoveGroupMembers(req)
	JsonBack(c, ret, message, nil)
}

func LeaveGroup(c *gin.Context) {
	var req request.LeaveGroupRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message := service.GroupInfoService.LeaveGroup(req)
	JsonBack(c, ret, message, nil)
}

func DismissGroup(c *gin.Context) {
	var req request.DismissGroupRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message := service.GroupInfoService.DismissGroup(req)
	JsonBack(c, ret, message, nil)
}

func LoadMyGroup(c *gin.Context) {
	var req request.LoadMyGroupRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message, groupsList := service.GroupInfoService.LoadMyGroup(req)
	JsonBack(c, ret, message, groupsList)
}

// ------------- Admin -------------

func GetGroupInfoList(c *gin.Context) {
	ret, message, groupInfoList := service.GroupInfoService.GetGroupInfoList()
	JsonBack(c, ret, message, groupInfoList)
}

func SetGroupsStatus(c *gin.Context) {
	var req request.SetGroupsStatusRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message := service.GroupInfoService.SetGroupsStatus(req)
	JsonBack(c, ret, message, nil)
}

func DeleteGroups(c *gin.Context) {
	var req request.DeleteGroupsRequest
	if err := c.BindJSON(&req); err != nil {
		zlog.Error(err.Error())
		JsonBack(c, -1, constants.SYSTEM_ERROR, nil)
		return
	}
	ret, message := service.GroupInfoService.DeleteGroups(req)
	JsonBack(c, ret, message, nil)
}
