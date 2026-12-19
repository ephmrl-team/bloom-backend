package message

import (
	"context"
	"database/sql"
	"errors"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (m *MessageApp) DeleteMessage(ctx context.Context, userID, messageID int, forEveryone bool) (*domain.MessageDeletion, bool, *domain.Chat, error) {
	message, err := m.messages.GetByIDRaw(messageID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, false, nil, domain.NotFound("message not found")
		}
		logger.LogError(err.Error(), "message-app")
		return nil, false, nil, domain.Failed("failed to get message")
	}

	chat, err := m.chats.GetChatByID(ctx, userID, message.ChatID)
	if err != nil {
		return nil, false, nil, err
	}

	if forEveryone && (message.AuthorID == nil || *message.AuthorID != userID) {
		return nil, false, nil, domain.Forbidden("only author can delete message for everyone")
	}

	deletion, created, err := m.messages.Delete(chat.ID, message.ID, userID, forEveryone)
	if err != nil {
		logger.LogError(err.Error(), "message-app")
		return nil, false, nil, domain.Failed("failed to delete message")
	}

	return deletion, created, chat, nil
}
