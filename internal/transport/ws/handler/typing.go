package handler

import (
	"context"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/transport/ws/events"
	"github.com/ephmrl-team/bloom-backend/internal/transport/ws/types"
)

func handleTyping(hub *types.Hub, session *domain.Session, chatID int, isTyping bool) {
	if chatID <= 0 {
		return
	}

	peerID, err := hub.Chats.GetChatPeer(context.Background(), session.UserID, chatID)
	if err != nil {
		return
	}

	if blocked, err := hub.Chats.IsBlockedBetween(session.UserID, peerID); err != nil || blocked {
		return
	}

	events.SendTyping(hub, peerID, chatID, session.PublicID, isTyping)
}
