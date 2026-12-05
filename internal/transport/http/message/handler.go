package message

import (
	"github.com/ephmrl-team/bloom-backend/internal/transport/ws/types"
)

type MessageHandler struct {
	chatApp    ChatApp
	messageApp MessageApp
	wsHub      *types.Hub
	pushApp    PushApp
}

func NewMessageHandler(chatApp ChatApp, messageApp MessageApp, wsHub *types.Hub, pushApp PushApp) *MessageHandler {
	return &MessageHandler{
		chatApp:    chatApp,
		messageApp: messageApp,
		wsHub:      wsHub,
		pushApp:    pushApp,
	}
}
