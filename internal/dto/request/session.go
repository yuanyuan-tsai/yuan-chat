package request

type GetSessionListRequest struct {
	OwnerId string `json:"owner_id"`
}

type CreateSessionRequest struct {
	SendId    string `json:"send_id"`
	ReceiveId string `json:"receive_id"`
}

type OpenSessionRequest struct {
	SendId    string `json:"send_id"`
	ReceiveId string `json:"receive_id"`
}

type DeleteSessionRequest struct {
	OwnerId   string `json:"owner_id"`
	SessionId string `json:"session_id"`
}
