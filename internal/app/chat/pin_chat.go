package chat

import (
	"context"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (c *ChatApp) PinChat(ctx context.Context, user_id, chatID int) (*domain.ChatPinState, error) {
	chat, err := c.GetChatByID(ctx, user_id, chatID)
	if err != nil {
		return nil, err
	}

	state, err := c.pins.Upsert(chat.ID, user_id)
	if err != nil {
		logger.LogError(err.Error(), "chat-app")
		return nil, domain.Failed("failed to pin chat")
	}

	return state, nil
}
