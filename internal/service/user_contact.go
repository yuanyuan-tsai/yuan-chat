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

type userContactService struct {
}

var UserContactService = new(userContactService)

func (s *userContactService) GetUserContactList(req request.GetContactListRequest) (int, string, []response.GetUserContactListResponse) {
	respString, err := RedisDB.GetKeyNIE("contact_user_list_" + req.OwnerId)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			var userContacts []model.UserContact
			res := dao.GormDB.Order("created_at DESC").Where("user_id = ? AND status != ?", req.OwnerId, enum.ContactStatusBeDelete).Find(&userContacts)
			if res.Error != nil {
				zlog.Error(res.Error.Error())
				return -1, constants.SYSTEM_ERROR, nil
			}
			if res.RowsAffected == 0 {
				zlog.Info("no user contact found")
				return 0, "successfully got user contact list", nil
			}

			var contactList []response.GetUserContactListResponse
			for _, contact := range userContacts {
				if contact.ContactType == enum.ContactTypeUser {
					var user model.UserInfo
					if res := dao.GormDB.First(&user, "uuid = ?", contact.ContactId); res.Error != nil {
						zlog.Error(res.Error.Error())
						return -1, constants.SYSTEM_ERROR, nil
					}

					contactList = append(contactList, response.GetUserContactListResponse{
						UserId:   user.Uuid,
						UserName: user.Nickname,
						Avatar:   user.Avatar,
					})
				}
			}

			respString, err := json.Marshal(contactList)
			if err != nil {
				zlog.Error(err.Error())
			}
			if err := RedisDB.SetKeyEx("contact_user_list_"+req.OwnerId, string(respString), time.Minute*constants.REDIS_TIMEOUT); err != nil {
				zlog.Error(err.Error())
			}

			return 0, "successfully got user contact list", contactList
		} else {
			zlog.Error(err.Error())
			return -1, constants.SYSTEM_ERROR, nil
		}
	}

	var contactList []response.GetUserContactListResponse
	if err := json.Unmarshal([]byte(respString), &contactList); err != nil {
		zlog.Error(err.Error())
	}
	return 0, "successfully got user contact list", contactList
}

// Only get group contacts where the user is not the owner
func (s *userContactService) GetGroupContactList(req request.GetContactListRequest) (int, string, []response.GetGroupContactListResponse) {
	respString, err := RedisDB.GetKeyNIE("contact_group_list_" + req.OwnerId)
	if err != nil {
		var groupContacts []model.UserContact
		res := dao.GormDB.Order("created_at DESC").Where("user_id = ? AND status != ? AND status != ?", req.OwnerId, enum.ContactStatusKickOutGroup, enum.ContactStatusQuitGroup).Find(&groupContacts)
		if res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR, nil
		}
		if res.RowsAffected == 0 {
			zlog.Info("no group contact found")
			return 0, "successfully got group contact list", nil
		}

		var groups []model.GroupInfo
		for _, contact := range groupContacts {
			if contact.ContactType == enum.ContactTypeGroup {
				var groupInfo model.GroupInfo
				if res := dao.GormDB.First(&groupInfo, "uuid = ?", contact.ContactId); res.Error != nil {
					zlog.Error(res.Error.Error())
					return -1, constants.SYSTEM_ERROR, nil
				}
				if groupInfo.OwnerId != req.OwnerId {
					groups = append(groups, groupInfo)
				}
			}
		}

		var groupContactList []response.GetGroupContactListResponse
		for _, g := range groups {
			groupContactList = append(groupContactList, response.GetGroupContactListResponse{
				GroupId:   g.Uuid,
				GroupName: g.Name,
				Avatar:    g.Avatar,
			})
		}

		respString, err := json.Marshal(groupContactList)
		if err != nil {
			zlog.Error(err.Error())
		}
		if err := RedisDB.SetKeyEx("contact_group_list_"+req.OwnerId, string(respString), time.Minute*constants.REDIS_TIMEOUT); err != nil {
			zlog.Error(err.Error())
		}

		return 0, "successfully got group contact list", groupContactList
	}

	var groupContactList []response.GetGroupContactListResponse
	if err := json.Unmarshal([]byte(respString), &groupContactList); err != nil {
		zlog.Error(err.Error())
	}
	return 0, "successfully got group contact list", groupContactList
}

func (s *userContactService) GetApplyList(req request.GetContactListRequest) (int, string, []response.GetApplyListResponse) {
	var contactApplyList []model.ContactApply
	res := dao.GormDB.Where("contact_id = ? AND status = ?", req.OwnerId, enum.ContactApplyStatusPending).Find(&contactApplyList)
	if res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR, nil
	}
	if res.RowsAffected == 0 {
		zlog.Info("no contact apply found")
		return 0, "successfully got apply list", nil
	}

	var applyList []response.GetApplyListResponse
	for _, apply := range contactApplyList {
		var message string
		if apply.Message == "" {
			message = "Apply message : None"
		} else {
			message = "Apply message : " + apply.Message
		}

		var user model.UserInfo
		if res := dao.GormDB.First(&user, "uuid = ?", apply.UserId); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR, nil
		}

		applyList = append(applyList, response.GetApplyListResponse{
			ContactId:     user.Uuid,
			ContactName:   user.Nickname,
			ContactAvatar: user.Avatar,
			Message:       message,
		})
	}

	return 0, "successfully got apply list", applyList
}

// Frontend has already determined that the caller is the group owner
func (s *userContactService) GetGroupApplyList(req request.GetContactListRequest) (int, string, []response.GetGroupApplyListResponse) {
	var contactApplyList []model.ContactApply
	res := dao.GormDB.Where("contact_id = ? AND status = ?", req.OwnerId, enum.ContactApplyStatusPending).Find(&contactApplyList)
	if res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR, nil
	}
	if res.RowsAffected == 0 {
		zlog.Info("no group apply found")
		return 0, "successfully got group apply list", nil
	}

	var applyList []response.GetGroupApplyListResponse
	for _, apply := range contactApplyList {
		var message string
		if apply.Message == "" {
			message = "Apply message : None"
		} else {
			message = "Apply message : " + apply.Message
		}

		var user model.UserInfo
		if res := dao.GormDB.First(&user, "uuid = ?", apply.UserId); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR, nil
		}

		applyList = append(applyList, response.GetGroupApplyListResponse{
			ContactId:     user.Uuid,
			ContactName:   user.Nickname,
			ContactAvatar: user.Avatar,
			Message:       message,
		})
	}

	return 0, "successfully got group apply list", applyList
}

// The prerequisite for calling this api is that the contact is not in a deleted or being deleted state, or the user is still in the group chat.
func (s *userContactService) GetContact(req request.GetContactRequest) (int, string, response.GetContactResponse) {
	if req.ContactId[0] == 'G' {
		var group model.GroupInfo
		if res := dao.GormDB.First(&group, "uuid = ?", req.ContactId); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR, response.GetContactResponse{}
		}
		if group.Status != enum.GroupStatusDisable {
			return 0, "successfully got contact", response.GetContactResponse{
				ContactId:        group.Uuid,
				ContactName:      group.Name,
				ContactAvatar:    group.Avatar,
				ContactNotice:    group.Notice,
				ContactAddMode:   group.AddMode,
				ContactMembers:   group.Members,
				ContactMemberCnt: group.MemberCnt,
				ContactOwnerId:   group.OwnerId,
			}
		} else {
			zlog.Info("the group is disabled")
			return -2, "the group is disabled", response.GetContactResponse{}
		}
	} else {
		var user model.UserInfo
		if res := dao.GormDB.First(&user, "uuid = ?", req.ContactId); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR, response.GetContactResponse{}
		}
		if user.Status != enum.UserStatusDisable {
			return 0, "successfully got contact", response.GetContactResponse{
				ContactId:        user.Uuid,
				ContactName:      user.Nickname,
				ContactAvatar:    user.Avatar,
				ContactBirthday:  user.Birthday,
				ContactEmail:     user.Email,
				ContactPhone:     user.Telephone,
				ContactGender:    user.Gender,
				ContactSignature: user.Signature,
			}
		} else {
			zlog.Info("the user is disabled")
			return -2, "the user is disabled", response.GetContactResponse{}
		}
	}
}

func (s *userContactService) ApplyContact(req request.ApplyContactRequest) (int, string) {
	if req.ContactId[0] == 'U' {
		var user model.UserInfo
		if res := dao.GormDB.Where("uuid = ?", req.ContactId).First(&user); res.Error != nil {
			if errors.Is(res.Error, gorm.ErrRecordNotFound) {
				zlog.Error("the contact user does not exist")
				return -2, "the contact user does not exist"
			} else {
				zlog.Error(res.Error.Error())
				return -1, constants.SYSTEM_ERROR
			}
		}

		if user.Status == enum.UserStatusDisable {
			zlog.Info("the contact user is disabled")
			return -2, "the contact user is disabled"
		}

		var contactApply model.ContactApply
		if res := dao.GormDB.Where("user_id = ? AND contact_id = ?", req.OwnerId, req.ContactId).First(&contactApply); res.Error != nil {
			if errors.Is(res.Error, gorm.ErrRecordNotFound) {
				contactApply = model.ContactApply{
					Uuid:        fmt.Sprintf("A%s", random.GetRandomStringWithDate(11)),
					UserId:      req.OwnerId,
					ContactId:   req.ContactId,
					ContactType: enum.ContactTypeUser,
					Status:      enum.ContactApplyStatusPending,
					Message:     req.Message,
					LastApplyAt: time.Now(),
				}
				if res := dao.GormDB.Create(&contactApply); res.Error != nil {
					zlog.Error(res.Error.Error())
					return -1, constants.SYSTEM_ERROR
				}
			} else {
				zlog.Error(res.Error.Error())
				return -1, constants.SYSTEM_ERROR
			}
		}

		if contactApply.Status == enum.ContactApplyStatusBlack {
			return -2, "the contact user has blocked you"
		}

		contactApply.Status = enum.ContactApplyStatusPending
		contactApply.Message = req.Message
		contactApply.LastApplyAt = time.Now()
		if res := dao.GormDB.Save(&contactApply); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR
		}
		return 0, "successfully applied for contact"
	} else if req.ContactId[0] == 'G' {
		var group model.GroupInfo
		if res := dao.GormDB.Where("uuid = ?", req.ContactId).First(&group); res.Error != nil {
			if errors.Is(res.Error, gorm.ErrRecordNotFound) {
				zlog.Error("the group does not exist")
				return -2, "the group does not exist"
			} else {
				zlog.Error(res.Error.Error())
				return -1, constants.SYSTEM_ERROR
			}
		}

		if group.Status == enum.GroupStatusDisable {
			zlog.Info("the group is disabled")
			return -2, "the group is disabled"
		}

		var contactApply model.ContactApply
		if res := dao.GormDB.Where("user_id = ? AND contact_id = ?", req.OwnerId, req.ContactId).First(&contactApply); res.Error != nil {
			if errors.Is(res.Error, gorm.ErrRecordNotFound) {
				contactApply = model.ContactApply{
					Uuid:        fmt.Sprintf("A%s", random.GetRandomStringWithDate(11)),
					UserId:      req.OwnerId,
					ContactId:   req.ContactId,
					ContactType: enum.ContactTypeGroup,
					Status:      enum.ContactApplyStatusPending,
					Message:     req.Message,
					LastApplyAt: time.Now(),
				}
			} else {
				zlog.Error(res.Error.Error())
				return -1, constants.SYSTEM_ERROR
			}
		}

		if contactApply.Status == enum.ContactApplyStatusBlack {
			return -2, "the group has blocked you"
		}

		contactApply.LastApplyAt = time.Now()
		contactApply.Status = enum.ContactApplyStatusPending
		contactApply.Message = req.Message
		if res := dao.GormDB.Save(&contactApply); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR
		}
		return 0, "successfully applied to join group"
	} else {
		return -2, "invalid contact ID"
	}
}

func (s *userContactService) PassContactApply(req request.PassContactApplyRequest) (int, string) {
	// req.OwnerId - userId / groupId
	var contactApply model.ContactApply
	if res := dao.GormDB.Where("contact_id = ? AND user_id = ?", req.OwnerId, req.ContactId).First(&contactApply); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}

	if req.OwnerId[0] == 'U' {
		var user model.UserInfo
		if res := dao.GormDB.Where("uuid = ?", req.ContactId).First(&user); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR
		}
		if user.Status == enum.UserStatusDisable {
			zlog.Info("the contact user is disabled")
			return -2, "the contact user is disabled"
		}
		contactApply.Status = enum.ContactApplyStatusAgree
		if res := dao.GormDB.Save(&contactApply); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR
		}

		nowTime := time.Now()

		u1Contact := model.UserContact{
			UserId:      req.OwnerId,
			ContactId:   req.ContactId,
			ContactType: enum.ContactTypeUser,
			Staus:       enum.ContactStatusNormal,
			CreatedAt:   nowTime,
			UpdatedAt:   nowTime,
		}
		if res := dao.GormDB.Create(&u1Contact); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR
		}

		u2Contact := model.UserContact{
			UserId:      req.ContactId,
			ContactId:   req.OwnerId,
			ContactType: enum.ContactTypeUser,
			Staus:       enum.ContactStatusNormal,
			CreatedAt:   nowTime,
			UpdatedAt:   nowTime,
		}
		if res := dao.GormDB.Create(&u2Contact); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR
		}

		if err := RedisDB.DeleteKeysWithPattern("contact_user_list_" + req.OwnerId); err != nil {
			zlog.Error(err.Error())
		}

		return 0, "successfully added contact"

	} else {
		var group model.GroupInfo
		if res := dao.GormDB.Where("uuid = ?", req.OwnerId).First(&group); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR
		}
		if group.Status == enum.GroupStatusDisable {
			return -2, "the group is disabled"
		}
		contactApply.Status = enum.ContactApplyStatusAgree
		if res := dao.GormDB.Save(&contactApply); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR
		}

		nowTime := time.Now()
		newContacts := model.UserContact{
			UserId:      req.ContactId,
			ContactId:   req.OwnerId,
			ContactType: enum.ContactTypeGroup,
			Staus:       enum.ContactStatusNormal,
			CreatedAt:   nowTime,
			UpdatedAt:   nowTime,
		}
		if res := dao.GormDB.Create(&newContacts); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR
		}

		var members []string
		if err := json.Unmarshal([]byte(group.Members), &members); err != nil {
			zlog.Error(err.Error())
			return -1, constants.SYSTEM_ERROR
		}
		members = append(members, req.ContactId)
		group.MemberCnt = len(members)
		group.Members, _ = json.Marshal(members)
		if res := dao.GormDB.Save(&group); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR
		}

		return 0, "successfully passed group join apply"
	}
}

func (s *userContactService) RefuseContactApply(req request.RefuseContactApplyRequest) (int, string) {
	// req.OwnerId - userId / groupId
	var contactApply model.ContactApply
	if res := dao.GormDB.Where("contact_id = ? AND user_id = ?", req.OwnerId, req.ContactId).First(&contactApply); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}
	contactApply.Status = enum.ContactApplyStatusRefuse
	if res := dao.GormDB.Save(&contactApply); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}

	if req.OwnerId[0] == 'U' {
		return 0, "successfully refused contact apply"
	} else {
		return 0, "successfully refused group join apply"
	}
}

func (s *userContactService) BlackContactApply(req request.BlackContactApplyRequest) (int, string) {
	var contactApply model.ContactApply
	if res := dao.GormDB.Where("contact_id = ? AND user_id = ?", req.OwnerId, req.ContactId).First(&contactApply); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}
	contactApply.Status = enum.ContactApplyStatusBlack
	if res := dao.GormDB.Save(&contactApply); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}
	return 0, "successfully blacked contact apply"
}

// Only for user contacts
func (s *userContactService) DeleteContact(req request.DeleteContactRequest) (int, string) {
	var deletedAt gorm.DeletedAt
	deletedAt.Time = time.Now()
	deletedAt.Valid = true

	if res := dao.GormDB.Model(&model.UserContact{}).Where("user_id = ? AND contact_id = ?", req.OwnerId, req.ContactId).Updates(map[string]interface{}{
		"status":     enum.ContactStatusDelete,
		"deleted_at": deletedAt,
	}); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}
	if res := dao.GormDB.Model(&model.UserContact{}).Where("user_id = ? AND contact_id = ?", req.ContactId, req.OwnerId).Updates(map[string]interface{}{
		"status":     enum.ContactStatusBeDelete,
		"deleted_at": deletedAt,
	}); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}

	if res := dao.GormDB.Model(&model.Session{}).Where("send_id = ? AND receive_id = ?", req.OwnerId, req.ContactId).Update("deleted_at", deletedAt); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}
	if res := dao.GormDB.Model(&model.Session{}).Where("send_id = ? AND receive_id = ?", req.ContactId, req.OwnerId).Update("deleted_at", deletedAt); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}

	if res := dao.GormDB.Model(&model.ContactApply{}).Where("contact_id = ? AND user_id = ?", req.OwnerId, req.ContactId).Update("deleted_at", deletedAt); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}
	if res := dao.GormDB.Model(&model.ContactApply{}).Where("contact_id = ? AND user_id = ?", req.ContactId, req.OwnerId).Update("deleted_at", deletedAt); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}

	if err := RedisDB.DeleteKeysWithPattern("contact_user_list_" + req.OwnerId); err != nil {
		zlog.Error(err.Error())
	}
	if err := RedisDB.DeleteKeysWithPattern("contact_user_list_" + req.ContactId); err != nil {
		zlog.Error(err.Error())
	}

	return 0, "successfully deleted contact"
}

func (s *userContactService) BlackContact(req request.BlackContactRequest) (int, string) {
	nowTime := time.Now()

	if res := dao.GormDB.Model(&model.UserContact{}).Where("user_id = ? AND contact_id = ?", req.OwnerId, req.ContactId).Updates(map[string]interface{}{
		"status":    enum.ContactStatusBlack,
		"update_at": nowTime,
	}); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}

	if res := dao.GormDB.Model(&model.ContactApply{}).Where("user_id = ? AND contact_id = ?", req.ContactId, req.OwnerId).Updates(map[string]interface{}{
		"status":    enum.ContactStatusBeBlack,
		"update_at": nowTime,
	}); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}

	// delete session
	var deletedAt gorm.DeletedAt
	deletedAt.Time = nowTime
	deletedAt.Valid = true
	if res := dao.GormDB.Model(&model.Session{}).Where("send_id = ? AND receive_id = ?", req.OwnerId, req.ContactId).Update("deleted_at", deletedAt); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}

	return 0, "successfully blacked contact"
}

func (s *userContactService) CancelBlackContact(req request.BlackContactRequest) (int, string) {
	// Due to the frontend settings, it is necessary to check whether OwnerId and ContactId are in a blocked or being blocked state.
	var blackContact model.UserContact
	if res := dao.GormDB.Where("user_id = ? AND contact_id = ? AND status = ?", req.OwnerId, req.ContactId, enum.ContactStatusBlack).First(&blackContact); res.Error != nil {
		if errors.Is(res.Error, gorm.ErrRecordNotFound) {
			zlog.Info("the contact is not in black status")
			return -2, "the contact is not in black status"
		} else {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR
		}
	}

	var beBlackContact model.ContactApply
	if res := dao.GormDB.Where("user_id = ? AND contact_id = ? AND status = ?", req.ContactId, req.OwnerId, enum.ContactStatusBeBlack).First(&beBlackContact); res.Error != nil {
		if errors.Is(res.Error, gorm.ErrRecordNotFound) {
			zlog.Info("the contact is not in be black status")
			return -2, "the contact is not in be black status"
		} else {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR
		}
	}

	blackContact.Staus = enum.ContactStatusNormal
	if res := dao.GormDB.Save(&blackContact); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}
	beBlackContact.Status = enum.ContactStatusNormal
	if res := dao.GormDB.Save(&beBlackContact); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}

	return 0, "successfully unblacked contact"
}
