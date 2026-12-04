package message

import (
	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (m *MessageApp) buildMessagesWithReply(chatID int, messages []*domain.Message) []*domain.MessageWithReply {
	result := make([]*domain.MessageWithReply, len(messages))
	rootIDs := make([]int, 0, len(messages))
	seen := make(map[int]bool, len(messages))

	for i, msg := range messages {
		messageWithReply := &domain.MessageWithReply{
			Message: *msg,
		}

		if msg.ReplyTo != nil {
			replyToMessage, err := m.messages.GetByID(*msg.ReplyTo)
			if err == nil && replyToMessage != nil && replyToMessage.ChatID == msg.ChatID {
				messageWithReply.ReplyToMessage = replyToMessage
			}
		}

		rootID := msg.ID
		if msg.ThreadRootID != nil {
			rootID = *msg.ThreadRootID
		}

		if !seen[rootID] {
			seen[rootID] = true
			rootIDs = append(rootIDs, rootID)
		}

		result[i] = messageWithReply
	}

	threads, err := m.messages.GetThreadInfo(chatID, rootIDs)
	if err != nil {
		logger.LogError(err.Error(), "message-app")
		return result
	}

	for _, message := range result {
		rootID := message.ID
		if message.ThreadRootID != nil {
			rootID = *message.ThreadRootID
		}

		if thread, ok := threads[rootID]; ok && thread.ReplyCount > 0 {
			message.Thread = thread
		}
	}

	return result
}
