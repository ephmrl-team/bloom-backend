package message

import (
	"context"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (m *MessageApp) GetChatReadInfo(ctx context.Context, userID, chatID int) (*domain.ChatReadInfo, error) {
	chat, err := m.chats.GetChatByID(ctx, userID, chatID)
	if err != nil {
		return nil, err
	}

	if chat.Type != "private" {
		return nil, domain.InvalidRequest("read receipts are not supported for group chats")
	}

	info, err := m.messages.GetChatReadInfo(chat.ID, userID)
	if err != nil {
		logger.LogError(err.Error(), "message-app")
		return nil, domain.Failed("failed to get chat read info")
	}

	return info, nil
}
