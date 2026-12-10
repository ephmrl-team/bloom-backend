package chat

import (
	"context"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (c *ChatApp) GetChatMuteInfo(ctx context.Context, user_id, chatID int) (*domain.ChatMuteInfo, error) {
	chat, err := c.GetChatByID(ctx, user_id, chatID)
	if err != nil {
		return nil, err
	}

	info, err := c.mutes.GetChatMuteInfo(chat.ID, user_id)
	if err != nil {
		logger.LogError(err.Error(), "chat-app")
		return nil, domain.Failed("failed to get chat mute info")
	}

	return info, nil
}
