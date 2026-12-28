package handler

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/transport/ws/events"
	"github.com/ephmrl-team/bloom-backend/internal/transport/ws/types"
)

func notifyChatPresence(hub *types.Hub, userID int, publicID string, chatID int, peerID int, online bool) {
	if blocked, err := hub.Chats.IsBlockedBetween(userID, peerID); err != nil || blocked {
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

	events.SendPresence(hub, peerID, chatID, publicID, online, lastSeenAt)
}

func notifyChatPresenceByID(hub *types.Hub, userID int, publicID string, chatID int, online bool) {
	peerID, err := hub.Chats.GetChatPeer(context.Background(), userID, chatID)
	if err != nil {
		return
	}

	notifyChatPresence(hub, userID, publicID, chatID, peerID, online)
}
