package events

import (
	"encoding/json"

	"github.com/ephmrl-team/bloom-backend/internal/transport/ws/types"
)

func SendTyping(hub *types.Hub, recipientID int, chatID int, userID string, isTyping bool) {
	outTyping := struct {
		Type     string `json:"type"`
		ChatID   int    `json:"chat_id"`
		UserID   string `json:"user_id"`
		IsTyping bool   `json:"is_typing"`
	}{
		Type:     "typing.update",
		ChatID:   chatID,
		UserID:   userID,
		IsTyping: isTyping,
	}

	b, err := json.Marshal(outTyping)
	if err != nil {
		return
	}

	hub.SendToUser(recipientID, b)
}
