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

type groupInfoService struct {
}

var GroupInfoService = new(groupInfoService)

func (s *groupInfoService) GetGroupInfo(req request.GetGroupInfoRequest) (int, string, *response.GetGroupInfoResponse) {
	respString, err := RedisDB.GetKeyNIE("group_info_" + req.GroupId)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			var group model.GroupInfo
			if res := dao.GormDB.First(&group, "uuid = ?", req.GroupId); res.Error != nil {
				zlog.Error(res.Error.Error())
				return -1, constants.SYSTEM_ERROR, nil
			}

			groupInfoResp := response.GetGroupInfoResponse{
				Uuid:      group.Uuid,
				Name:      group.Name,
				Notice:    group.Notice,
				Avatar:    group.Avatar,
				MemberCnt: group.MemberCnt,
				OwnerId:   group.OwnerId,
				AddMode:   group.AddMode,
				Status:    group.Status,
			}
			if group.DeletedAt.Valid {
				groupInfoResp.IsDeleted = true
			} else {
				groupInfoResp.IsDeleted = false
			}

			respString, err := json.Marshal(groupInfoResp)
			if err != nil {
				zlog.Error(err.Error())
			}
			if err := RedisDB.SetKeyEx("group_info_"+req.GroupId, string(respString), time.Minute*constants.REDIS_TIMEOUT); err != nil {
				zlog.Error(err.Error())
			}

			return 0, "successfully got group info", &groupInfoResp
		} else {
			zlog.Error(err.Error())
			return -1, constants.SYSTEM_ERROR, nil
		}
	}

	var groupInfoResp response.GetGroupInfoResponse
	if err := json.Unmarshal([]byte(respString), &groupInfoResp); err != nil {
		zlog.Error(err.Error())
	}
	return 0, "successfully got group info", &groupInfoResp
}

func (s *groupInfoService) GetGroupMemberList(req request.GetGroupMemberListRequest) (int, string, []response.GetGroupMemberListResponse) {
	respString, err := RedisDB.GetKeyNIE("group_member_list_" + req.GroupId)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			var group model.GroupInfo
			if res := dao.GormDB.First(&group, "uuid = ?", req.GroupId); res.Error != nil {
				zlog.Error(res.Error.Error())
				return -1, constants.SYSTEM_ERROR, nil
			}

			var memberIds []string
			if err := json.Unmarshal(group.Members, &memberIds); err != nil {
				zlog.Error(err.Error())
				return -1, constants.SYSTEM_ERROR, nil
			}

			var groupMemberList []response.GetGroupMemberListResponse
			for _, memberId := range memberIds {
				var user model.UserInfo
				if res := dao.GormDB.First(&user, "uuid = ?", memberId); res.Error != nil {
					zlog.Error(res.Error.Error())
					return -1, constants.SYSTEM_ERROR, nil
				}
				groupMemberList = append(groupMemberList, response.GetGroupMemberListResponse{
					UserId:   user.Uuid,
					Nickname: user.Nickname,
					Avatar:   user.Avatar,
				})
			}

			respString, err := json.Marshal(groupMemberList)
			if err != nil {
				zlog.Error(err.Error())
			}
			if err := RedisDB.SetKeyEx("group_member_list_"+req.GroupId, string(respString), time.Minute*constants.REDIS_TIMEOUT); err != nil {
				zlog.Error(err.Error())
			}

			return 0, "successfully got group member list", groupMemberList
		} else {
			zlog.Error(err.Error())
			return -1, constants.SYSTEM_ERROR, nil
		}
	}

	var groupMemberList []response.GetGroupMemberListResponse
	if err := json.Unmarshal([]byte(respString), &groupMemberList); err != nil {
		zlog.Error(err.Error())
	}

	return 0, "successfully got group member list", groupMemberList
}

func (s *groupInfoService) CreateGroup(req request.CreateGroupRequest) (int, string) {
	group := model.GroupInfo{
		Uuid:      fmt.Sprintf("G%s", random.GetRandomStringWithDate(11)),
		Name:      req.Name,
		Notice:    req.Notice,
		OwnerId:   req.OwnerId,
		MemberCnt: 1,
		AddMode:   req.AddMode,
		Avatar:    req.Avatar,
		Status:    enum.GroupStatusNormal,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	var members = []string{req.OwnerId}
	var err error
	group.Members, err = json.Marshal(members)
	if err != nil {
		zlog.Error(err.Error())
		return -1, constants.SYSTEM_ERROR
	}
	if res := dao.GormDB.Create(&group); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}

	// Add group to user's contact list
	contact := model.UserContact{
		UserId:      req.OwnerId,
		ContactId:   group.Uuid,
		ContactType: enum.ContactTypeGroup,
		Staus:       enum.ContactStatusNormal,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if res := dao.GormDB.Create(&contact); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}

	// Invalidate cache
	if err := RedisDB.DeleteKeysWithPattern("contact_mygroup_list_" + group.OwnerId); err != nil {
		zlog.Error(err.Error())
	}

	return 0, "successfully created group"
}

func (s *groupInfoService) CheckGroupAddMode(req request.CheckGroupAddModeRequest) (int, string, int8) {
	respString, err := RedisDB.GetKeyNIE("group_info_" + req.GroupId)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			var group model.GroupInfo
			if res := dao.GormDB.First(&group, "uuid = ?", req.GroupId); res.Error != nil {
				zlog.Error(res.Error.Error())
				return -1, constants.SYSTEM_ERROR, 0
			}

			return 0, "successfully checked group add mode", group.AddMode
		} else {
			zlog.Error(err.Error())
			return -1, constants.SYSTEM_ERROR, 0
		}
	}

	groupInfo := response.GetGroupInfoResponse{}
	if err := json.Unmarshal([]byte(respString), &groupInfo); err != nil {
		zlog.Error(err.Error())
	}

	return 0, "successfully checked group add mode", groupInfo.AddMode
}

func (s *groupInfoService) EnterGroupDiretly(req request.EnterGroupDiretlyRequest) (int, string) {
	// ownerId is group id
	var group model.GroupInfo
	if res := dao.GormDB.First(&group, "uuid = ?", req.OwnerId); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}

	var memberIds []string
	if err := json.Unmarshal(group.Members, &memberIds); err != nil {
		zlog.Error(err.Error())
		return -1, constants.SYSTEM_ERROR
	}
	memberIds = append(memberIds, req.ContactId)
	if members, err := json.Marshal(memberIds); err != nil {
		zlog.Error(err.Error())
		return -1, constants.SYSTEM_ERROR
	} else {
		group.Members = members
	}
	group.MemberCnt += 1
	if res := dao.GormDB.Save(&group); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}

	contact := model.UserContact{
		UserId:      req.ContactId,
		ContactId:   group.Uuid,
		ContactType: enum.ContactTypeGroup,
		Staus:       enum.ContactStatusNormal,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if res := dao.GormDB.Create(&contact); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}

	if err := RedisDB.DeleteKeysWithPattern("contact_group_list_" + req.ContactId); err != nil {
		zlog.Error(err.Error())
	}
	if err := RedisDB.DeleteKeysWithPattern("group_info_" + req.OwnerId); err != nil {
		zlog.Error(err.Error())
	}
	if err := RedisDB.DeleteKeysWithPattern("group_member_list_" + req.OwnerId); err != nil {
		zlog.Error(err.Error())
	}
	if err := RedisDB.DeleteKeysWithPattern("group_session_list_" + req.OwnerId); err != nil {
		zlog.Error(err.Error())
	}

	return 0, "successfully entered group directly"
}

func (s *groupInfoService) UpdateGroupInfo(req request.UpdateGroupInfoRequest) (int, string) {
	var group model.GroupInfo
	if res := dao.GormDB.First(&group, "uuid = ?", req.OwnerId); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}

	if req.Name != "" {
		group.Name = req.Name
	}
	if req.Avatar != "" {
		group.Avatar = req.Avatar
	}
	if req.AddMode != -1 {
		group.AddMode = req.AddMode
	}
	if req.Notice != "" {
		group.Notice = req.Notice
	}
	if res := dao.GormDB.Save(&group); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}

	var sessions []model.Session
	if res := dao.GormDB.Where("receive_id = ?", req.GroupId).Find(&sessions); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}
	for _, session := range sessions {
		session.ReceiveName = req.Name
		session.Avatar = req.Avatar
		if res := dao.GormDB.Save(&session); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR
		}
	}

	if err := RedisDB.DeleteKeysWithPattern("group_info_" + req.GroupId); err != nil {
		zlog.Error(err.Error())
	}

	return 0, "successfully updated group info"
}

func (s *groupInfoService) RemoveGroupMembers(req request.RemoveGroupMembersRequest) (int, string) {
	var group model.GroupInfo
	if res := dao.GormDB.First(&group, "uuid = ?", req.GroupId); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}

	var deletedAt gorm.DeletedAt
	deletedAt.Time = time.Now()
	deletedAt.Valid = true
	var memberIds []string
	if err := json.Unmarshal(group.Members, &memberIds); err != nil {
		zlog.Error(err.Error())
		return -1, constants.SYSTEM_ERROR
	}
	for _, removeId := range req.UuidList {
		if removeId == group.OwnerId {
			return -2, "cannot remove group owner"
		}
		for i, memberId := range memberIds {
			if memberId == removeId {
				memberIds = append(memberIds[:i], memberIds[i+1:]...)
				break
			}
		}
		group.MemberCnt -= 1

		if res := dao.GormDB.Model(&model.Session{}).Where("send_id = ? AND receive_id = ?", removeId, req.GroupId).Update("deleted_at", deletedAt); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR
		}
		if res := dao.GormDB.Model(&model.UserContact{}).Where("user_id = ? AND contact_id = ?", removeId, req.GroupId).Updates(map[string]interface{}{
			"deleted_at": deletedAt,
			"status":     enum.ContactStatusKickOutGroup,
		}); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR
		}
		if res := dao.GormDB.Model(&model.ContactApply{}).Where("user_id = ? AND contact_id = ?", removeId, req.GroupId).Update("deleted_at", deletedAt); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR
		}
	}
	group.Members, _ = json.Marshal(memberIds)
	if res := dao.GormDB.Save(&group); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}

	if err := RedisDB.DeleteKeysWithPattern("group_info_" + req.GroupId); err != nil {
		zlog.Error(err.Error())
	}
	if err := RedisDB.DeleteKeysWithPattern("group_member_list_" + req.GroupId); err != nil {
		zlog.Error(err.Error())
	}
	if err := RedisDB.DeleteKeysWithPattern("group_session_list_" + req.GroupId); err != nil {
		zlog.Error(err.Error())
	}
	if err := RedisDB.DeleteKeysWithPattern("contact_group_list_"); err != nil {
		zlog.Error(err.Error())
	}

	return 0, "successfully removed group members"
}

func (s *groupInfoService) LeaveGroup(req request.LeaveGroupRequest) (int, string) {
	var group model.GroupInfo
	if res := dao.GormDB.First(&group, "uuid = ?", req.GroupId); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}

	var memberIds []string
	if err := json.Unmarshal(group.Members, &memberIds); err != nil {
		zlog.Error(err.Error())
		return -1, constants.SYSTEM_ERROR
	}
	for i, memberId := range memberIds {
		if memberId == req.UserId {
			memberIds = append(memberIds[:i], memberIds[i+1:]...)
			break
		}
	}

	if members, err := json.Marshal(memberIds); err != nil {
		zlog.Error(err.Error())
		return -1, constants.SYSTEM_ERROR
	} else {
		group.Members = members
	}
	group.MemberCnt -= 1
	if res := dao.GormDB.Save(&group); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}

	var deletedAt gorm.DeletedAt
	deletedAt.Time = time.Now()
	deletedAt.Valid = true

	if res := dao.GormDB.Model(&model.Session{}).Where("send_id = ? AND receive_id = ?", req.UserId, req.GroupId).Update("deleted_at", deletedAt); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}

	if res := dao.GormDB.Model(&model.UserContact{}).Where("user_id = ? AND contact_id = ?", req.UserId, req.GroupId).Updates(map[string]interface{}{
		"deleted_at": deletedAt,
		"status":     enum.ContactStatusQuitGroup,
	}); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}

	if res := dao.GormDB.Model(&model.ContactApply{}).Where("user_id = ? AND contact_id = ?", req.UserId, req.GroupId).Update("deleted_at", deletedAt); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}

	if err := RedisDB.DeleteKeysWithPattern("group_info_" + req.GroupId); err != nil {
		zlog.Error(err.Error())
	}
	if err := RedisDB.DeleteKeysWithPattern("group_member_list_" + req.GroupId); err != nil {
		zlog.Error(err.Error())
	}
	if err := RedisDB.DeleteKeysWithPattern("group_session_list_" + req.UserId); err != nil {
		zlog.Error(err.Error())
	}
	if err := RedisDB.DeleteKeysWithPattern("contact_mygroup_list_" + req.UserId); err != nil {
		zlog.Error(err.Error())
	}
	if err := RedisDB.DeleteKeysWithPattern("session_" + req.UserId + "_" + req.GroupId); err != nil {
		zlog.Error(err.Error())
	}

	return 0, "successfully left group"
}

func (s *groupInfoService) DismissGroup(req request.DismissGroupRequest) (int, string) {
	var deletedAt gorm.DeletedAt
	deletedAt.Time = time.Now()
	deletedAt.Valid = true

	if res := dao.GormDB.Model(&model.GroupInfo{}).Where("uuid = ?", req.GroupId).Updates(map[string]interface{}{
		"deleted_at": deletedAt,
		"updated_at": deletedAt.Time,
		"status":     enum.GroupStatusDissolve,
	}); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}

	var sessions []model.Session
	if res := dao.GormDB.Where("receive_id = ?", req.GroupId).Find(&sessions); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}
	for _, session := range sessions {
		session.DeletedAt = deletedAt
		if res := dao.GormDB.Model(&session).Updates(map[string]interface{}{
			"deleted_at": deletedAt,
		}); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR
		}
	}

	var userContacts []model.UserContact
	if res := dao.GormDB.Where("contact_id = ?", req.GroupId).Find(&userContacts); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}
	for _, userContact := range userContacts {
		userContact.DeletedAt = deletedAt
		if res := dao.GormDB.Model(&userContact).Updates(map[string]interface{}{
			"deleted_at": deletedAt,
		}); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR
		}
	}

	var applys []model.ContactApply
	if res := dao.GormDB.Where("contact_id = ?", req.GroupId).Find(&applys); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}
	for _, apply := range applys {
		apply.DeletedAt = deletedAt
		if res := dao.GormDB.Model(&apply).Updates(map[string]interface{}{
			"deleted_at": deletedAt,
		}); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR
		}
	}

	if err := RedisDB.DeleteKeysWithPattern("group_info_" + req.GroupId); err != nil {
		zlog.Error(err.Error())
	}
	if err := RedisDB.DeleteKeysWithPattern("group_member_list_" + req.GroupId); err != nil {
		zlog.Error(err.Error())
	}
	if err := RedisDB.DeleteKeysWithPattern("group_session_list_" + req.OwnerId); err != nil {
		zlog.Error(err.Error())
	}
	if err := RedisDB.DeleteKeysWithPattern("contact_mygroup_list_" + req.OwnerId); err != nil {
		zlog.Error(err.Error())
	}
	if err := RedisDB.DeleteKeysWithPattern("contact_group_list_"); err != nil {
		zlog.Error(err.Error())
	}

	return 0, "successfully dismissed group"
}

func (s *groupInfoService) LoadMyGroup(req request.LoadMyGroupRequest) (int, string, []response.LoadMyGroupResponse) {
	respString, err := RedisDB.GetKeyNIE("contact_mygroup_list_" + req.OwnerId)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			var groupList []model.GroupInfo
			if res := dao.GormDB.Order("created_at DESC").Where("owner_id = ?", req.OwnerId).Find(&groupList); res.Error != nil {
				zlog.Error(res.Error.Error())
				return -1, constants.SYSTEM_ERROR, nil
			}

			var groupListResp []response.LoadMyGroupResponse
			for _, group := range groupList {
				groupListResp = append(groupListResp, response.LoadMyGroupResponse{
					GroupId:   group.Uuid,
					GroupName: group.Name,
					Avatar:    group.Avatar,
				})
			}

			respString, err := json.Marshal(groupListResp)
			if err != nil {
				zlog.Error(err.Error())
			}
			if err := RedisDB.SetKeyEx("contact_mygroup_list_"+req.OwnerId, string(respString), time.Minute*constants.REDIS_TIMEOUT); err != nil {
				zlog.Error(err.Error())
			}

			return 0, "successfully loaded my groups", groupListResp
		} else {
			zlog.Error(err.Error())
			return -1, constants.SYSTEM_ERROR, nil
		}
	}

	var groupListResp []response.LoadMyGroupResponse
	if err := json.Unmarshal([]byte(respString), &groupListResp); err != nil {
		zlog.Error(err.Error())
	}
	return 0, "successfully loaded my groups", groupListResp
}

// ------------- Admin -------------

func (s *groupInfoService) GetGroupInfoList() (int, string, []response.GetGroupInfoListResponse) {
	var groupInfos []model.GroupInfo
	if res := dao.GormDB.Unscoped().Find(&groupInfos); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR, nil
	}

	var groupInfoList []response.GetGroupInfoListResponse
	for _, group := range groupInfos {
		groupInfoList = append(groupInfoList, response.GetGroupInfoListResponse{
			Uuid:      group.Uuid,
			Name:      group.Name,
			OwnerId:   group.OwnerId,
			Status:    group.Status,
			IsDeleted: group.DeletedAt.Valid,
		})
	}

	return 0, "successfully got group info list", groupInfoList
}

func (s *groupInfoService) SetGroupsStatus(req request.SetGroupsStatusRequest) (int, string) {
	var deletedAt gorm.DeletedAt
	deletedAt.Time = time.Now()
	deletedAt.Valid = true

	for _, uuid := range req.UuidList {
		if res := dao.GormDB.Model(&model.GroupInfo{}).Where("uuid = ?", uuid).Update("status", req.Status); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR
		}

		if req.Status == enum.GroupStatusDisable {
			var sessions []model.Session
			if res := dao.GormDB.Where("receive_id = ?", uuid).Find(&sessions); res.Error != nil {
				zlog.Error(res.Error.Error())
				return -1, constants.SYSTEM_ERROR
			}
			for _, session := range sessions {
				session.DeletedAt = deletedAt
				if res := dao.GormDB.Save(&session); res.Error != nil {
					zlog.Error(res.Error.Error())
					return -1, constants.SYSTEM_ERROR
				}
			}
		}
	}

	for _, uuid := range req.UuidList {
		if err := RedisDB.DeleteKeysWithPattern("group_info_" + uuid); err != nil {
			zlog.Error(err.Error())
		}
	}

	return 0, "successfully set groups status"
}

func (s *groupInfoService) DeleteGroups(req request.DeleteGroupsRequest) (int, string) {
	for _, uuid := range req.UuidList {
		var deletedAt gorm.DeletedAt
		deletedAt.Time = time.Now()
		deletedAt.Valid = true

		if res := dao.GormDB.Model(&model.GroupInfo{}).Where("uuid = ?", uuid).Updates(map[string]interface{}{
			"deleted_at": deletedAt,
			"updated_at": deletedAt.Time,
			"status":     enum.GroupStatusDisable,
		}); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR
		}

		var sessions []model.Session
		if res := dao.GormDB.Where("receive_id = ?", uuid).Find(&sessions); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR
		}
		for _, session := range sessions {
			if res := dao.GormDB.Model(&session).Update("deleted_at", deletedAt); res.Error != nil {
				zlog.Error(res.Error.Error())
				return -1, constants.SYSTEM_ERROR
			}
		}

		var userContacts []model.UserContact
		if res := dao.GormDB.Where("contact_id = ?", uuid).Find(&userContacts); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR
		}
		for _, userContact := range userContacts {
			if res := dao.GormDB.Model(&userContact).Update("deleted_at", deletedAt); res.Error != nil {
				zlog.Error(res.Error.Error())
				return -1, constants.SYSTEM_ERROR
			}
		}

		var applys []model.ContactApply
		if res := dao.GormDB.Where("contact_id = ?", uuid).Find(&applys); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR
		}
		for _, apply := range applys {
			if res := dao.GormDB.Model(&apply).Update("deleted_at", deletedAt); res.Error != nil {
				zlog.Error(res.Error.Error())
				return -1, constants.SYSTEM_ERROR
			}
		}

		if err := RedisDB.DeleteKeysWithPattern("group_info_" + uuid); err != nil {
			zlog.Error(err.Error())
		}
		if err := RedisDB.DeleteKeysWithPattern("group_member_list_" + uuid); err != nil {
			zlog.Error(err.Error())
		}
	}

	if err := RedisDB.DeleteKeysWithPrefix("contact_group_list"); err != nil {
		zlog.Error(err.Error())
	}
	if err := RedisDB.DeleteKeysWithPrefix("contact_mygroup_list"); err != nil {
		zlog.Error(err.Error())
	}
	if err := RedisDB.DeleteKeysWithPrefix("group_session_list"); err != nil {
		zlog.Error(err.Error())
	}

	return 0, "successfully deleted groups"
}
