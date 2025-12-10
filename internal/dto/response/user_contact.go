package response

import "encoding/json"

type GetUserContactListResponse struct {
	UserId   string `json:"user_id"`
	UserName string `json:"user_name"`
	Avatar   string `json:"avatar"`
}

type GetGroupContactListResponse struct {
	GroupId   string `json:"group_id"`
	GroupName string `json:"group_name"`
	Avatar    string `json:"avatar"`
}

type GetApplyListResponse struct {
	ContactId     string `json:"contact_id"`
	ContactName   string `json:"contact_name"`
	ContactAvatar string `json:"contact_avatar"`
	Message       string `json:"message"`
}

type GetGroupApplyListResponse struct {
	ContactId     string `json:"contact_id"`
	ContactName   string `json:"contact_name"`
	ContactAvatar string `json:"contact_avatar"`
	Message       string `json:"message"`
}

type GetContactResponse struct {
	ContactId        string          `json:"contact_id"`
	ContactName      string          `json:"contact_name"`
	ContactAvatar    string          `json:"contact_avatar"`
	ContactPhone     string          `json:"contact_phone"`
	ContactEmail     string          `json:"contact_email"`
	ContactGender    int8            `json:"contact_gender"`
	ContactSignature string          `json:"contact_signature"`
	ContactBirthday  string          `json:"contact_birthday"`
	ContactNotice    string          `json:"contact_notice"`
	ContactMembers   json.RawMessage `json:"contact_members"`
	ContactMemberCnt int             `json:"contact_member_cnt"`
	ContactOwnerId   string          `json:"contact_owner_id"`
	ContactAddMode   int8            `json:"contact_add_mode"`
}
