package request

type GetContactListRequest struct {
	OwnerId string `json:"owner_id"`
}

type GetContactRequest struct {
	ContactId string `json:"contact_id"`
}

type ApplyContactRequest struct {
	OwnerId   string `json:"owner_id"`
	ContactId string `json:"contact_id"`
	Message   string `json:"message"`
}

type PassContactApplyRequest struct {
	OwnerId   string `json:"owner_id"`
	ContactId string `json:"contact_id"`
}

type RefuseContactApplyRequest struct {
	OwnerId   string `json:"owner_id"`
	ContactId string `json:"contact_id"`
}

type BlackContactApplyRequest struct {
	OwnerId   string `json:"owner_id"`
	ContactId string `json:"contact_id"`
}

type DeleteContactRequest struct {
	OwnerId   string `json:"owner_id"`
	ContactId string `json:"contact_id"`
}

type BlackContactRequest struct {
	OwnerId   string `json:"owner_id"`
	ContactId string `json:"contact_id"`
}
