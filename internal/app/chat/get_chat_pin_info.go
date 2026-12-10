package chat

import (
	"context"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (c *ChatApp) GetChatPinInfo(ctx context.Context, user_id, chatID int) (*domain.ChatPinInfo, error) {
	chat, err := c.GetChatByID(ctx, user_id, chatID)
	if err != nil {
		return nil, err
	}

	info, err := c.pins.GetChatPinInfo(chat.ID, user_id)
	if err != nil {
		logger.LogError(err.Error(), "chat-app")
		return nil, domain.Failed("failed to get chat pin info")
	}

	return info, nil
}
