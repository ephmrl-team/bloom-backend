package events

import (
	"encoding/json"

	"github.com/ephmrl-team/bloom-backend/internal/transport/ws/types"
)

func SendChatPin(hub *types.Hub, recipientID int, chatID int, isPinned bool) {
	outPin := struct {
		Type     string `json:"type"`
		ChatID   int    `json:"chat_id"`
		IsPinned bool   `json:"is_pinned"`
	}{
		Type:     "chat.pin",
		ChatID:   chatID,
		IsPinned: isPinned,
	}

	b, err := json.Marshal(outPin)
	if err != nil {
		return
	}

	hub.SendToUser(recipientID, b)
}
