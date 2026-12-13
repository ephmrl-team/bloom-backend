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

	chat, err := hub.Chats.GetChatByID(context.Background(), session.UserID, chatID)
	if err != nil {
		return
	}

	if chat.Type != "private" {
		return
	}

	other := hub.Chats.GetOtherMember(chat, session.UserID)
	if other == nil {
		return
	}

	if blocked, err := hub.Chats.IsBlockedBetween(session.UserID, other.ID); err != nil || blocked {
		return
	}

	events.SendTyping(hub, other.ID, chat.ID, session.PublicID, isTyping)
}
