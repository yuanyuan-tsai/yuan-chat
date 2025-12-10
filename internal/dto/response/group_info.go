package response

type GetGroupInfoResponse struct {
	Uuid      string `json:"uuid"`
	Name      string `json:"name"`
	Notice    string `json:"notice"`
	MemberCnt int    `json:"member_cnt"`
	OwnerId   string `json:"owner_id"`
	AddMode   int8   `json:"add_mode"`
	Status    int8   `json:"status"`
	Avatar    string `json:"avatar"`
	IsDeleted bool   `json:"is_deleted"`
}

type GetGroupMemberListResponse struct {
	UserId   string `json:"user_id"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
}

type LoadMyGroupResponse struct {
	GroupId   string `json:"group_id"`
	GroupName string `json:"group_name"`
	Avatar    string `json:"avatar"`
}

// ------------- Admin -------------

type GetGroupInfoListResponse struct {
	Uuid      string `json:"uuid"`
	Name      string `json:"name"`
	OwnerId   string `json:"owner_id"`
	Status    int8   `json:"status"`
	IsDeleted bool   `json:"is_deleted"`
}
