package message

import (
	"context"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (m *MessageApp) GetMessageDeletions(ctx context.Context, userID, chatID, afterID, count int) (*domain.MessageDeletions, error) {
	chat, err := m.chats.GetChatByID(ctx, userID, chatID)
	if err != nil {
		return nil, err
	}

	deletions, err := m.messages.GetDeletionsAfter(chat.ID, userID, afterID, count)
	if err != nil {
		logger.LogError(err.Error(), "message-app")
		return nil, domain.Failed("failed to get message deletions")
	}

	lastID := afterID
	if len(deletions) > 0 {
		lastID = deletions[len(deletions)-1].ID
	}

	return &domain.MessageDeletions{
		Deletions: deletions,
		LastID:    lastID,
	}, nil
}
