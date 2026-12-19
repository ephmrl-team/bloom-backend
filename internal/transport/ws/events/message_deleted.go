package events

import (
	"encoding/json"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/transport/ws/types"
)

func SendMessageDeleted(hub *types.Hub, recipientID int, deletion *domain.MessageDeletion) {
	event := struct {
		Type        string    `json:"type"`
		ID          int       `json:"id"`
		ChatID      int       `json:"chat_id"`
		MessageIDs  []int     `json:"message_ids"`
		ForEveryone bool      `json:"for_everyone"`
		DeletedAt   time.Time `json:"deleted_at"`
	}{
		Type:        "message.deleted",
		ID:          deletion.ID,
		ChatID:      deletion.ChatID,
		MessageIDs:  []int{deletion.MessageID},
		ForEveryone: deletion.ForEveryone,
		DeletedAt:   deletion.DeletedAt,
	}

	b, err := json.Marshal(event)
	if err != nil {
		return
	}

	hub.SendToUser(recipientID, b)
}
