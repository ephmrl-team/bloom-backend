package message

import (
	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (m *MessageApp) buildMessagesWithReply(chatID, userID int, messages []*domain.Message) []*domain.MessageWithReply {
	result := make([]*domain.MessageWithReply, len(messages))
	rootIDs := make([]int, 0, len(messages))
	seen := make(map[int]bool, len(messages))
	replyIDs := make([]int, 0)
	seenReply := make(map[int]bool)

	for i, msg := range messages {
		messageWithReply := &domain.MessageWithReply{
			Message: *msg,
		}

		if msg.ReplyTo != nil && !seenReply[*msg.ReplyTo] {
			seenReply[*msg.ReplyTo] = true
			replyIDs = append(replyIDs, *msg.ReplyTo)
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

	if len(replyIDs) > 0 {
		replyMessages, err := m.messages.GetByIDs(replyIDs, userID)
		if err != nil {
			logger.LogError(err.Error(), "message-app")
		} else {
			for i, msg := range messages {
				if msg.ReplyTo == nil {
					continue
				}
				replyToMessage, ok := replyMessages[*msg.ReplyTo]
				if ok && replyToMessage != nil && replyToMessage.ChatID == msg.ChatID {
					result[i].ReplyToMessage = replyToMessage
				}
			}
		}
	}

	threads, err := m.messages.GetThreadInfo(chatID, userID, rootIDs)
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
