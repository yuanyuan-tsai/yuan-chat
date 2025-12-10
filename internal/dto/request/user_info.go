package request

type RegisterRequest struct {
	Telephone   string `json:"telephone,omitempty"`
	Email       string `json:"email,omitempty"`
	Password    string `json:"password,omitempty"`
	Nickname    string `json:"nickname,omitempty"`
	SmsCode     string `json:"sms_code,omitempty"`
	GoogleToken string `json:"google_token,omitempty"`
}

type LoginRequest struct {
	Telephone   string `json:"telephone,omitempty"`
	Email       string `json:"email,omitempty"`
	Password    string `json:"password,omitempty"`
	GoogleToken string `json:"google_token,omitempty"`
}

type SendSmsCodeRequest struct {
	Telephone string `json:"telephone"`
}

type SmsLoginRequest struct {
	Telephone string `json:"telephone"`
	SmsCode   string `json:"sms_code"`
}

type UpdateUserInfoRequest struct {
	Uuid      string `json:"uuid"`
	Nickname  string `json:"nickname"`
	Avatar    string `json:"avatar"`
	Email     string `json:"email"`
	Gender    string `json:"gender"`
	Birthday  string `json:"birthday"`
	Signature string `json:"signature"`
}

type GetUserInfoRequest struct {
	Uuid string `json:"uuid"`
}

// ------------- Admin -------------

type GetUserInfoListRequest struct {
	OwnerId string `json:"owner_id"`
}

type AbleUsersRequest struct {
	UuidList []string `json:"uuid_list"`
	IsAdmin  int8     `json:"is_admin"`
}
