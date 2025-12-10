package response

type GetUserSessionListResponse struct {
	SessionId string `json:"session_id"`
	Avatar    string `json:"avatar"`
	UserId    string `json:"user_id"`
	UserName  string `json:"user_name"`
}

type GetGroupSessionListResponse struct {
	SessionId string `json:"session_id"`
	Avatar    string `json:"avatar"`
	GroupId   string `json:"group_id"`
	GroupName string `json:"group_name"`
}
