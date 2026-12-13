package events

import (
	"encoding/json"

	"github.com/ephmrl-team/bloom-backend/internal/transport/ws/types"
)

func SendChatDeleted(hub *types.Hub, recipientID int, chatID int) {
	event := struct {
		Type   string `json:"type"`
		ChatID int    `json:"chat_id"`
	}{
		Type:   "chat.deleted",
		ChatID: chatID,
	}

	b, err := json.Marshal(event)
	if err != nil {
		return
	}

	hub.SendToUser(recipientID, b)
}
