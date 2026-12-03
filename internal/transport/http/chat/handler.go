package chat

import "github.com/ephmrl-team/bloom-backend/internal/transport/ws/types"

type ChatHandler struct {
	chatApp     ChatApp
	userApp     UserApp
	messageApp  MessageApp
	presenceApp PresenceApp
	wsHub       *types.Hub
}

func NewChatHandler(chatApp ChatApp, userApp UserApp, messageApp MessageApp, presenceApp PresenceApp, wsHub *types.Hub) *ChatHandler {
	return &ChatHandler{
		chatApp:     chatApp,
		userApp:     userApp,
		messageApp:  messageApp,
		presenceApp: presenceApp,
		wsHub:       wsHub,
	}
}
