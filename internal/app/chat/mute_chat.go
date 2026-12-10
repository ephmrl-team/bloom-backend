package chat

import (
	"context"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (c *ChatApp) MuteChat(ctx context.Context, user_id, chatID int) (*domain.ChatMuteState, error) {
	chat, err := c.GetChatByID(ctx, user_id, chatID)
	if err != nil {
		return nil, err
	}

	state, err := c.mutes.Upsert(chat.ID, user_id)
	if err != nil {
		logger.LogError(err.Error(), "chat-app")
		return nil, domain.Failed("failed to mute chat")
	}

	return state, nil
}
