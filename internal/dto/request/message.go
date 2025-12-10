package request

type GetMessageListRequest struct {
	User1Id string `json:"user1_id"`
	User2Id string `json:"user2_id"`
}

type GetGroupMessageListRequest struct {
	GroupId string `json:"group_id"`
}
