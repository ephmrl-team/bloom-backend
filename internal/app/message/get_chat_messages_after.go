package message

import (
	"context"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (m *MessageApp) GetChatMessagesAfter(ctx context.Context, user_id, chatID, afterID, count int) ([]*domain.MessageWithReply, error) {
	chat, err := m.chats.GetChatByID(ctx, user_id, chatID)
	if err != nil {
		return nil, err
	}

	var messages []*domain.Message
	if afterID == 0 {
		messages, err = m.messages.GetChatLatestMessages(chat.ID, user_id, count)
	} else {
		messages, err = m.messages.GetChatMessagesAfter(chat.ID, user_id, afterID, count)
	}
	if err != nil {
		logger.LogError(err.Error(), "message-app")
		return nil, domain.Failed("failed to get messages")
	}

	return m.buildMessagesWithReply(chat.ID, user_id, messages), nil
}
