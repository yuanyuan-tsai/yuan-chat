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
	"yuan_chat/internal/service/sms"
	"yuan_chat/pkg/constants"
	"yuan_chat/pkg/enum"
	"yuan_chat/pkg/util/random"
	"yuan_chat/pkg/zlog"

	"github.com/go-redis/redis/v8"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type userInfoService struct {
}

var UserInfoService = new(userInfoService)

func passwordMatch(stored string, plain string) bool {
	if stored == "" {
		return plain == ""
	}
	// bcrypt hashes start with $2a$ or $2b$ or $2y$
	if len(stored) > 4 && stored[0] == '$' {
		if err := bcrypt.CompareHashAndPassword([]byte(stored), []byte(plain)); err == nil {
			return true
		}
		return false
	}
	// fallback to plaintext comparison for legacy accounts
	return stored == plain
}

func (s *userInfoService) Register(req request.RegisterRequest) (int, string, *response.RegisterResponse) {
	// Support email-based registration and telephone (SMS) registration.
	// If email is provided, register by email (no SMS required).
	if req.Email != "" {
		ret, msg := s.checkEmailExists(req.Email)
		if ret != 0 {
			return ret, msg, nil
		}

		var user = model.UserInfo{
			Uuid:      "U" + random.GetRandomStringWithDate(11),
			Email:     req.Email,
			Nickname:  req.Nickname,
			Avatar:    "./static/avatar/default.jpg",
			CreatedAt: time.Now(),
			IsAdmin:   0,
			Status:    enum.UserStatusNormal,
		}

		// Hash password if provided
		if req.Password != "" {
			hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
			if err != nil {
				zlog.Error(err.Error())
				return -1, constants.SYSTEM_ERROR, nil
			}
			user.Password = string(hashed)
		} else {
			user.Password = ""
		}

		if res := dao.GormDB.Create(&user); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR, nil
		}

		resp := &response.RegisterResponse{
			Uuid:      user.Uuid,
			Nickname:  user.Nickname,
			Telephone: user.Telephone,
			Email:     user.Email,
			Avatar:    user.Avatar,
			Gender:    user.Gender,
			Birthday:  user.Birthday,
			Signature: user.Signature,
			IsAdmin:   user.IsAdmin,
			Status:    user.Status,
		}
		year, month, day := user.CreatedAt.Date()
		resp.CreatedAt = fmt.Sprintf("%d.%d.%d", year, month, day)

		return 0, "successfully registered", resp
	}

	// Telephone registration (existing flow) requires SMS code
	key := "auth_code_" + req.Telephone
	code, err := RedisDB.GetKey(key)
	if err != nil {
		zlog.Error(err.Error())
		return -1, constants.SYSTEM_ERROR, nil
	}
	if code == "" || code != req.SmsCode {
		message := "invalid verification code"
		zlog.Info(message)
		return -2, message, nil
	} else {
		if err := RedisDB.DeleteKey(key); err != nil {
			zlog.Error(err.Error())
			return -1, constants.SYSTEM_ERROR, nil
		}
	}

	ret, msg := s.checkTelephoneExists(req.Telephone)
	if ret != 0 {
		return ret, msg, nil
	}

	var user = model.UserInfo{
		Uuid:      "U" + random.GetRandomStringWithDate(11),
		Telephone: req.Telephone,
		Nickname:  req.Nickname,
		Avatar:    "./static/avatar/default.jpg", // default avatar --- TODO
		CreatedAt: time.Now(),
		IsAdmin:   0,
		Status:    enum.UserStatusNormal,
	}

	if req.Password != "" {
		hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			zlog.Error(err.Error())
			return -1, constants.SYSTEM_ERROR, nil
		}
		user.Password = string(hashed)
	} else {
		user.Password = ""
	}

	if res := dao.GormDB.Create(&user); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR, nil
	}

	resp := &response.RegisterResponse{
		Uuid:      user.Uuid,
		Nickname:  user.Nickname,
		Telephone: user.Telephone,
		Email:     user.Email,
		Avatar:    user.Avatar,
		Gender:    user.Gender,
		Birthday:  user.Birthday,
		Signature: user.Signature,
		IsAdmin:   user.IsAdmin,
		Status:    user.Status,
	}
	year, month, day := user.CreatedAt.Date()
	resp.CreatedAt = fmt.Sprintf("%d.%d.%d", year, month, day)

	return 0, "successfully registered", resp
}

func (s *userInfoService) checkTelephoneExists(telephone string) (int, string) {
	var user model.UserInfo
	if res := dao.GormDB.Where("telephone = ?", telephone).First(&user); res.Error != nil {
		if res.Error == gorm.ErrRecordNotFound {
			return 0, ""
		}
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}
	message := "telephone already registered"
	zlog.Info(message)
	return -2, message
}

func (s *userInfoService) checkEmailExists(email string) (int, string) {
	var user model.UserInfo
	if res := dao.GormDB.Where("email = ?", email).First(&user); res.Error != nil {
		if res.Error == gorm.ErrRecordNotFound {
			return 0, ""
		}
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}
	message := "email already registered"
	zlog.Info(message)
	return -2, message
}

func (s *userInfoService) Login(req request.LoginRequest) (int, string, *response.LoginResponse) {
	password := req.Password
	var user model.UserInfo
	// Support login by email or telephone. Google OAuth handled separately by OAuth controller.
	if req.Email != "" {
		if res := dao.GormDB.Where("email = ?", req.Email).First(&user); res.Error != nil {
			if res.Error == gorm.ErrRecordNotFound {
				message := "email not registered"
				zlog.Error(message)
				return -2, message, nil
			}
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR, nil
		}

		if !passwordMatch(user.Password, password) {
			message := "incorrect password"
			zlog.Info(message)
			return -2, message, nil
		}
	} else {
		if res := dao.GormDB.Where("telephone = ?", req.Telephone).First(&user); res.Error != nil {
			if res.Error == gorm.ErrRecordNotFound {
				message := "telephone not registered"
				zlog.Error(message)
				return -2, message, nil
			}
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR, nil
		}

		if !passwordMatch(user.Password, password) {
			message := "incorrect password"
			zlog.Info(message)
			return -2, message, nil
		}
	}

	resp := &response.LoginResponse{
		Uuid:      user.Uuid,
		Nickname:  user.Nickname,
		Telephone: user.Telephone,
		Email:     user.Email,
		Avatar:    user.Avatar,
		Gender:    user.Gender,
		Birthday:  user.Birthday,
		Signature: user.Signature,
		IsAdmin:   user.IsAdmin,
		Status:    user.Status,
	}
	year, month, day := user.CreatedAt.Date()
	resp.CreatedAt = fmt.Sprintf("%d.%d.%d", year, month, day)

	return 0, "successfully logged in", resp
}

func (s *userInfoService) SendSmsCode(req request.SendSmsCodeRequest) (int, string) {
	return sms.VerificationCode(req.Telephone)
}

func (s *userInfoService) SmsLogin(req request.SmsLoginRequest) (int, string, *response.LoginResponse) {
	var user model.UserInfo
	if res := dao.GormDB.Where("telephone = ?", req.Telephone).First(&user); res.Error != nil {
		if res.Error == gorm.ErrRecordNotFound {
			message := "telephone not registered"
			zlog.Error(message)
			return -2, message, nil
		}
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR, nil
	}

	key := "auth_code_" + req.Telephone
	code, err := RedisDB.GetKey(key)
	if err != nil {
		zlog.Error(err.Error())
		return -1, constants.SYSTEM_ERROR, nil
	}
	if code == "" || code != req.SmsCode {
		message := "invalid verification code"
		zlog.Info(message)
		return -2, message, nil
	} else {
		if err := RedisDB.DeleteKey(key); err != nil {
			zlog.Error(err.Error())
			return -1, constants.SYSTEM_ERROR, nil
		}
	}

	resp := &response.LoginResponse{
		Uuid:      user.Uuid,
		Nickname:  user.Nickname,
		Telephone: user.Telephone,
		Email:     user.Email,
		Avatar:    user.Avatar,
		Gender:    user.Gender,
		Birthday:  user.Birthday,
		Signature: user.Signature,
		IsAdmin:   user.IsAdmin,
		Status:    user.Status,
	}
	year, month, day := user.CreatedAt.Date()
	resp.CreatedAt = fmt.Sprintf("%d.%d.%d", year, month, day)

	return 0, "successfully logged in via sms", resp
}

func (s *userInfoService) UpdateUserInfo(req request.UpdateUserInfoRequest) (int, string) {
	var user model.UserInfo
	if res := dao.GormDB.First(&user, "uuid = ?", req.Uuid); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}

	if req.Nickname != "" {
		user.Nickname = req.Nickname
	}
	if req.Email != "" {
		user.Email = req.Email
	}
	if req.Avatar != "" {
		user.Avatar = req.Avatar
	}
	if req.Gender != "" {
		switch req.Gender {
		case "male", "男":
			user.Gender = 0
		case "female", "女":
			user.Gender = 1
		}
	}
	if req.Signature != "" {
		user.Signature = req.Signature
	}
	if req.Birthday != "" {
		user.Birthday = req.Birthday
	}

	if res := dao.GormDB.Save(&user); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}

	if err := RedisDB.DeleteKeysWithPattern("user_info_" + req.Uuid); err != nil {
		zlog.Error(err.Error())
	}

	return 0, "successfully updated user info"
}

func (s *userInfoService) GetUserInfo(req request.GetUserInfoRequest) (int, string, *response.GetUserInfoResponse) {
	respString, err := RedisDB.GetKey("user_info_" + req.Uuid)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			zlog.Info("cache miss for user info, uuid: " + req.Uuid)
			var user model.UserInfo
			if res := dao.GormDB.Where("uuid = ?", req.Uuid).Find(&user); res.Error != nil {
				zlog.Error(res.Error.Error())
				return -1, constants.SYSTEM_ERROR, nil
			}

			resp := &response.GetUserInfoResponse{
				Uuid:      user.Uuid,
				Telephone: user.Telephone,
				Nickname:  user.Nickname,
				Avatar:    user.Avatar,
				Email:     user.Email,
				Gender:    user.Gender,
				Birthday:  user.Birthday,
				Signature: user.Signature,
				CreatedAt: user.CreatedAt.Format("2006-01-02 15:04:05"),
				IsAdmin:   user.IsAdmin,
				Status:    user.Status,
			}

			respString, err := json.Marshal(resp)
			if err != nil {
				zlog.Error(err.Error())
			}
			if err := RedisDB.SetKeyEx("user_info_"+req.Uuid, string(respString), time.Minute*constants.REDIS_TIMEOUT); err != nil {
				zlog.Error(err.Error())
			}

			return 0, "successfully got user info", resp
		} else {
			zlog.Error(err.Error())
			return -1, constants.SYSTEM_ERROR, nil
		}
	}

	var resp response.GetUserInfoResponse
	if err := json.Unmarshal([]byte(respString), &resp); err != nil {
		zlog.Error(err.Error())
		return -1, constants.SYSTEM_ERROR, nil
	}

	return 0, "successfully got user info", &resp
}

// ------------- Admin -------------

func (s *userInfoService) GetUserInfoList(req request.GetUserInfoListRequest) (int, string, []response.GetUserInfoListResponse) {
	var users []model.UserInfo
	if res := dao.GormDB.Unscoped().Where("uuid != ?", req.OwnerId).Find(&users); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR, nil
	}

	var userInfoList []response.GetUserInfoListResponse
	for _, user := range users {
		userInfoList = append(userInfoList, response.GetUserInfoListResponse{
			Uuid:      user.Uuid,
			Nickname:  user.Nickname,
			Telephone: user.Telephone,
			Status:    user.Status,
			IsAdmin:   user.IsAdmin,
			IsDeleted: user.DeletedAt.Valid,
		})
	}

	return 0, "successfully got user info list", userInfoList
}

func (s *userInfoService) AbleUsers(req request.AbleUsersRequest) (int, string) {
	var users []model.UserInfo
	if res := dao.GormDB.Where("uuid IN (?)", req.UuidList).Find(&users); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}

	for _, user := range users {
		user.Status = enum.UserStatusNormal
		if res := dao.GormDB.Save(&user); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR
		}
	}

	// user status changed, need real-time update contact lists users
	// delete related cache
	if err := RedisDB.DeleteKeysWithPattern("contact_user_list_"); err != nil {
		zlog.Error(err.Error())
	}

	return 0, "successfully enabled users"
}

func (s *userInfoService) DisableUsers(req request.AbleUsersRequest) (int, string) {
	var users []model.UserInfo
	if res := dao.GormDB.Where("uuid IN (?)", req.UuidList).Find(&users); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}

	for _, user := range users {
		user.Status = enum.UserStatusDisable
		if res := dao.GormDB.Save(&user); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR
		}

		var sessions []model.Session
		if res := dao.GormDB.Where("user_id = ? OR receive_id = ?", user.Uuid, user.Uuid).Find(&sessions); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR
		}
		var deletedAt gorm.DeletedAt
		deletedAt.Time = time.Now()
		deletedAt.Valid = true
		for _, session := range sessions {
			session.DeletedAt = deletedAt
			if res := dao.GormDB.Save(&session); res.Error != nil {
				zlog.Error(res.Error.Error())
				return -1, constants.SYSTEM_ERROR
			}
		}
	}

	// user status changed, need real-time update contact lists users
	// delete related cache
	if err := RedisDB.DeleteKeysWithPattern("contact_user_list_"); err != nil {
		zlog.Error(err.Error())
	}

	return 0, "successfully disabled users"
}

func (s *userInfoService) DeleteUsers(req request.AbleUsersRequest) (int, string) {
	var users []model.UserInfo
	if res := dao.GormDB.Where("uuid IN (?)", req.UuidList).Find(&users); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}

	var deletedAt gorm.DeletedAt
	deletedAt.Time = time.Now()
	deletedAt.Valid = true
	for _, user := range users {
		user.DeletedAt = deletedAt
		if res := dao.GormDB.Save(&user); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR
		}

		var sessions []model.Session
		if res := dao.GormDB.Where("user_id = ? OR receive_id = ?", user.Uuid, user.Uuid).Find(&sessions); res.Error != nil {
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

		var userContacts []model.UserContact
		if res := dao.GormDB.Where("user_id = ? OR contact_id = ?", user.Uuid, user.Uuid).Find(&userContacts); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR
		}
		for _, userContact := range userContacts {
			userContact.DeletedAt = deletedAt
			if res := dao.GormDB.Save(&userContact); res.Error != nil {
				zlog.Error(res.Error.Error())
				return -1, constants.SYSTEM_ERROR
			}
		}

		var applys []model.ContactApply
		if res := dao.GormDB.Where("user_id = ? or contact_id = ?", user.Uuid, user.Uuid).Find(&applys); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR
		}
		for _, apply := range applys {
			apply.DeletedAt = deletedAt
			if res := dao.GormDB.Save(&apply); res.Error != nil {
				zlog.Error(res.Error.Error())
				return -1, constants.SYSTEM_ERROR
			}
		}
	}

	// user status changed, need real-time update contact lists users
	// delete related cache
	if err := RedisDB.DeleteKeysWithPattern("contact_user_list_"); err != nil {
		zlog.Error(err.Error())
	}

	return 0, "successfully deleted users"
}

func (s *userInfoService) SetAdmin(req request.AbleUsersRequest) (int, string) {
	var users []model.UserInfo
	if res := dao.GormDB.Where("uuid IN (?)", req.UuidList).Find(&users); res.Error != nil {
		zlog.Error(res.Error.Error())
		return -1, constants.SYSTEM_ERROR
	}

	for _, user := range users {
		user.IsAdmin = req.IsAdmin
		if res := dao.GormDB.Save(&user); res.Error != nil {
			zlog.Error(res.Error.Error())
			return -1, constants.SYSTEM_ERROR
		}
	}

	return 0, "successfully set users admin status"
}
