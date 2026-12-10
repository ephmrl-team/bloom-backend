package chat

import (
	"context"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (c *ChatApp) UnmuteChat(ctx context.Context, user_id, chatID int) error {
	chat, err := c.GetChatByID(ctx, user_id, chatID)
	if err != nil {
		return err
	}

	if err := c.mutes.Delete(chat.ID, user_id); err != nil {
		logger.LogError(err.Error(), "chat-app")
		return domain.Failed("failed to unmute chat")
	}

	return nil
}
