package request

type GetGroupInfoRequest struct {
	GroupId string `json:"group_id"`
}

type GetGroupMemberListRequest struct {
	GroupId string `json:"group_id"`
}

type CreateGroupRequest struct {
	OwnerId string `json:"owner_id"`
	Name    string `json:"name"`
	Notice  string `json:"notice"`
	AddMode int8   `json:"add_mode"`
	Avatar  string `json:"avatar"`
}

type CheckGroupAddModeRequest struct {
	GroupId string `json:"group_id"`
}

type EnterGroupDiretlyRequest struct {
	OwnerId   string `json:"owner_id"`
	ContactId string `json:"contact_id"`
}

type UpdateGroupInfoRequest struct {
	GroupId string `json:"group_id"`
	OwnerId string `json:"owner_id"`
	Name    string `json:"name"`
	Avatar  string `json:"avatar"`
	AddMode int8   `json:"add_mode"`
	Notice  string `json:"notice"`
}

type RemoveGroupMembersRequest struct {
	GroupId  string   `json:"group_id"`
	OwnerId  string   `json:"owner_id"`
	UuidList []string `json:"uuid_list"`
}

type LeaveGroupRequest struct {
	GroupId string `json:"group_id"`
	UserId  string `json:"user_id"`
}

type DismissGroupRequest struct {
	GroupId string `json:"group_id"`
	OwnerId string `json:"owner_id"`
}

type LoadMyGroupRequest struct {
	OwnerId string `json:"owner_id"`
}

// ------------- Admin -------------

type SetGroupsStatusRequest struct {
	UuidList []string `json:"uuid_list"`
	Status   int8     `json:"status"`
}

type DeleteGroupsRequest struct {
	UuidList []string `json:"uuid_list"`
}
