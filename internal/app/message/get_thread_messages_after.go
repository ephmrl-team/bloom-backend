package message

import (
	"context"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (m *MessageApp) GetThreadMessagesAfter(ctx context.Context, userID, chatID, messageID, afterID, count int) (*domain.ThreadMessages, error) {
	chat, root, err := m.resolveThread(ctx, userID, chatID, messageID)
	if err != nil {
		return nil, err
	}

	var replies []*domain.Message
	if afterID == 0 {
		replies, err = m.messages.GetThreadLatestMessages(chat.ID, root.ID, userID, count)
	} else {
		replies, err = m.messages.GetThreadMessagesAfter(chat.ID, root.ID, userID, afterID, count)
	}
	if err != nil {
		logger.LogError(err.Error(), "message-app")
		return nil, domain.Failed("failed to get thread messages")
	}

	messages := make([]*domain.Message, 0, len(replies)+1)
	messages = append(messages, root)
	messages = append(messages, replies...)

	hydrated := m.buildMessagesWithReply(chat.ID, userID, messages)

	result := &domain.ThreadMessages{
		Root:    hydrated[0],
		Replies: hydrated[1:],
	}

	if len(replies) > 0 {
		oldest := replies[0]
		newest := replies[len(replies)-1]

		if exists, err := m.messages.HasThreadMessagesBefore(chat.ID, root.ID, userID, oldest.ID); err != nil {
			logger.LogError(err.Error(), "message-app")
		} else {
			result.HasBefore = exists
		}

		if afterID != 0 {
			if exists, err := m.messages.HasThreadMessagesAfter(chat.ID, root.ID, userID, newest.ID); err != nil {
				logger.LogError(err.Error(), "message-app")
			} else {
				result.HasAfter = exists
			}
		}
	}

	return result, nil
}
