package message

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (m *MessageApp) UpdateMessagesSeenStatus(ctx context.Context, userID, chatID int, messageIDs []int) ([]int, *domain.ChatReadState, *domain.Chat, error) {
	chat, err := m.chats.GetChatByID(ctx, userID, chatID)
	if err != nil {
		return nil, nil, nil, err
	}

	if chat.Type != "private" {
		return nil, nil, nil, domain.InvalidRequest("read receipts are not supported for group chats")
	}

	if len(messageIDs) == 0 {
		return nil, nil, nil, domain.InvalidData("no message ids provided")
	}

	validMessages, err := m.messages.FilterMessageIDsByChat(chat.ID, userID, messageIDs)
	if err != nil {
		logger.LogError(err.Error(), "message-app")
		return nil, nil, nil, domain.Failed("failed to update message seen status")
	}

	if len(validMessages) == 0 {
		return nil, nil, nil, domain.InvalidData("no valid messages to update")
	}

	lastReadMessageID := validMessages[len(validMessages)-1]

	state, err := m.messages.MarkChatRead(chat.ID, userID, lastReadMessageID, time.Now())
	if err != nil {
		logger.LogError(err.Error(), "message-app")
		return nil, nil, nil, domain.Failed("failed to update message seen status")
	}

	return validMessages, state, chat, nil
}
