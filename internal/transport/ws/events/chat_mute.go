package events

import (
	"encoding/json"

	"github.com/ephmrl-team/bloom-backend/internal/transport/ws/types"
)

func SendChatMute(hub *types.Hub, recipientID int, chatID int, isMuted bool) {
	outMute := struct {
		Type    string `json:"type"`
		ChatID  int    `json:"chat_id"`
		IsMuted bool   `json:"is_muted"`
	}{
		Type:    "chat.mute",
		ChatID:  chatID,
		IsMuted: isMuted,
	}

	b, err := json.Marshal(outMute)
	if err != nil {
		return
	}

	hub.SendToUser(recipientID, b)
}
