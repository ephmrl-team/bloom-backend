package message

import (
	"context"
	"database/sql"
	"errors"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (m *MessageApp) resolveThread(ctx context.Context, userID, chatID, messageID int) (*domain.Chat, *domain.Message, error) {
	chat, err := m.chats.GetChatByID(ctx, userID, chatID)
	if err != nil {
		return nil, nil, err
	}

	message, err := m.messages.GetByID(messageID, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil, domain.NotFound("message not found")
		}
		logger.LogError(err.Error(), "message-app")
		return nil, nil, domain.Failed("failed to get message")
	}

	if message == nil || message.ChatID != chat.ID {
		return nil, nil, domain.NotFound("message not found")
	}

	rootID := message.ID
	if message.ThreadRootID != nil {
		rootID = *message.ThreadRootID
	}

	root, err := m.messages.GetByID(rootID, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil, domain.NotFound("thread not found")
		}
		logger.LogError(err.Error(), "message-app")
		return nil, nil, domain.Failed("failed to get thread")
	}

	if root == nil || root.ChatID != chat.ID {
		return nil, nil, domain.NotFound("thread not found")
	}

	return chat, root, nil
}
