package message

import (
	"context"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (m *MessageApp) GetChatMessagesBefore(ctx context.Context, user_id, chatID, beforeID, count int) ([]*domain.MessageWithReply, error) {
	chat, err := m.chats.GetChatByID(ctx, user_id, chatID)
	if err != nil {
		return nil, err
	}

	messages, err := m.messages.GetChatMessagesBefore(chat.ID, user_id, beforeID, count)
	if err != nil {
		logger.LogError(err.Error(), "message-app")
		return nil, domain.Failed("failed to get messages")
	}

	return m.buildMessagesWithReply(chat.ID, user_id, messages), nil
}
