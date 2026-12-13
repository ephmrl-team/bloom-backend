package events

import (
	"encoding/json"

	"github.com/ephmrl-team/bloom-backend/internal/transport/ws/types"
)

func SendUserBlock(hub *types.Hub, recipientID int, userID string, isBlocked bool) {
	event := struct {
		Type      string `json:"type"`
		UserID    string `json:"user_id"`
		IsBlocked bool   `json:"is_blocked"`
	}{
		Type:      "user.block",
		UserID:    userID,
		IsBlocked: isBlocked,
	}

	b, err := json.Marshal(event)
	if err != nil {
		return
	}

	hub.SendToUser(recipientID, b)
}
