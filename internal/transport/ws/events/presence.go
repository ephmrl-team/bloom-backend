package events

import (
	"encoding/json"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/transport/ws/types"
)

func SendPresence(hub *types.Hub, recipientID int, chatID int, userID string, online bool, lastSeenAt *time.Time) {
	outPresence := struct {
		Type       string     `json:"type"`
		ChatID     int        `json:"chat_id"`
		UserID     string     `json:"user_id"`
		Online     bool       `json:"online"`
		LastSeenAt *time.Time `json:"last_seen_at"`
	}{
		Type:       "presence.update",
		ChatID:     chatID,
		UserID:     userID,
		Online:     online,
		LastSeenAt: lastSeenAt,
	}

	b, err := json.Marshal(outPresence)
	if err != nil {
		return
	}

	hub.SendToUser(recipientID, b)
}
