package events

import (
	"encoding/json"

	"github.com/ephmrl-team/bloom-backend/internal/transport/ws/types"
)

func SendRecording(hub *types.Hub, recipientID int, chatID int, userID string, isRecording bool) {
	outRecording := struct {
		Type        string `json:"type"`
		ChatID      int    `json:"chat_id"`
		UserID      string `json:"user_id"`
		IsRecording bool   `json:"is_recording"`
	}{
		Type:        "recording.update",
		ChatID:      chatID,
		UserID:      userID,
		IsRecording: isRecording,
	}

	b, err := json.Marshal(outRecording)
	if err != nil {
		return
	}

	hub.SendToUser(recipientID, b)
}
