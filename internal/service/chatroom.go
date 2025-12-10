package service

import (
	"yuan_chat/internal/dto/request"
	"yuan_chat/internal/dto/response"
)

type chatRoomService struct{}

var ChatRoomService = new(chatRoomService)

type chatRoomKey struct {
	ownerId   string
	contactId string
}

var chatRooms = make(map[chatRoomKey][]string)

func (s *chatRoomService) GetCurContactListInChatRoom(req request.GetCurContactListInChatRoomRequest) (int, string, []response.CurContactListInChatRoomResponse) {
	var resp []response.CurContactListInChatRoomResponse
	for _, contactId := range chatRooms[chatRoomKey{ownerId: req.OwnerId, contactId: req.ContactId}] {
		resp = append(resp, response.CurContactListInChatRoomResponse{
			ContactId: contactId,
		})
	}
	return 0, "successfully got current contact list in chat room", resp
}
