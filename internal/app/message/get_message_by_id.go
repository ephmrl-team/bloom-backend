package message

import (
	"context"
	"database/sql"
	"errors"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (m *MessageApp) GetMessageByID(ctx context.Context, user_id, id int) (*domain.MessageWithReply, error) {
	message, err := m.messages.GetByID(id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.NotFound("message not found")
		}
		logger.LogError(err.Error(), "message-app")
		return nil, domain.Failed("failed to get message")
	}

	if message == nil {
		return nil, domain.NotFound("message not found")
	}

	_, chaterr := m.chats.GetChatByID(ctx, user_id, message.ChatID)
	if chaterr != nil {
		return nil, chaterr
	}

	result := &domain.MessageWithReply{
		Message: *message,
	}

	if message.ReplyTo != nil {
		replyToMessage, err := m.messages.GetByID(*message.ReplyTo)
		if err == nil && replyToMessage != nil && replyToMessage.ChatID == message.ChatID {
			result.ReplyToMessage = replyToMessage
		}
	}

	return result, nil
}
