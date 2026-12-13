package handler

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/transport/ws/events"
	"github.com/ephmrl-team/bloom-backend/internal/transport/ws/types"
)

func notifyChatPresence(hub *types.Hub, chat *domain.Chat, userID int, publicID string, online bool) {
	other := hub.Chats.GetOtherMember(chat, userID)
	if other == nil {
		return
	}

	if blocked, err := hub.Chats.IsBlockedBetween(userID, other.ID); err != nil || blocked {
		return
	}

	var lastSeenAt *time.Time
	if !online {
		now := time.Now()
		lastSeenAt = &now

		_ = hub.Presence.Touch(userID)

		if value, err := hub.Presence.GetLastSeen(userID); err == nil && value != nil {
			lastSeenAt = value
		}
	}

	events.SendPresence(hub, other.ID, chat.ID, publicID, online, lastSeenAt)
}

func notifyChatPresenceByID(hub *types.Hub, userID int, publicID string, chatID int, online bool) {
	chat, err := hub.Chats.GetChatByID(context.Background(), userID, chatID)
	if err != nil {
		return
	}

	notifyChatPresence(hub, chat, userID, publicID, online)
}
