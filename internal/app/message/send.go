package message

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
	"github.com/ephmrl-team/bloom-backend/internal/pointer"
)

func (m *MessageApp) Send(ctx context.Context, user_id int, message *domain.SocketMessage) (*domain.MessageWithReply, *domain.Chat, bool, error) {
	if len(message.Ciphertext) > domain.MaxMessageCiphertextSize {
		return nil, nil, false, domain.InvalidData("ciphertext too large")
	}

	chat, err := m.chats.GetChatByID(ctx, user_id, message.ChatID)
	if err != nil {
		return nil, nil, false, err
	}

	if chat.Type == "private" {
		if other := m.chats.GetOtherMember(chat, user_id); other != nil {
			blocked, err := m.blocks.IsBlockedBetween(user_id, other.ID)
			if err != nil {
				logger.LogError(err.Error(), "message-app")
				return nil, nil, false, domain.Failed("failed to check block state")
			}
			if blocked {
				return nil, nil, false, domain.UserBlocked("user is blocked")
			}
		}
	}

	var replyTo *domain.Message
	var threadRootID *int
	if message.ReplyTo != 0 {
		reply_to_message, err := m.messages.GetByID(message.ReplyTo, user_id)
		if err != nil || reply_to_message == nil || reply_to_message.ChatID != chat.ID {
			return nil, nil, false, domain.NotFound("reply to message not found")
		}
		replyTo = reply_to_message

		if reply_to_message.ThreadRootID != nil {
			threadRootID = reply_to_message.ThreadRootID
		} else {
			threadRootID = pointer.Intptr(reply_to_message.ID)
		}
	}

	newMessage, replayed, err := m.messages.Create(&domain.Message{
		Version:         message.Version,
		Ciphertext:      message.Ciphertext,
		Nonce:           message.Nonce,
		Salt:            message.Salt,
		ChatID:          message.ChatID,
		AuthorID:        pointer.Intptr(user_id),
		ReplyTo:         pointer.Intptr(message.ReplyTo),
		ThreadRootID:    threadRootID,
		ClientMessageID: pointer.Strptr(message.ClientMessageID),
	})
	if err != nil {
		logger.LogError(err.Error(), "message-app")
		return nil, nil, false, domain.Failed("failed to create message")
	}

	if chat.Type == "private" {
		if _, err := m.messages.MarkChatRead(chat.ID, user_id, newMessage.ID, time.Now()); err != nil {
			logger.LogError(err.Error(), "message-app")
		}
	}

	createdMessage := &domain.MessageWithReply{
		Message:        *newMessage,
		ReplyToMessage: replyTo,
	}

	if newMessage.ThreadRootID != nil {
		threads, err := m.messages.GetThreadInfo(chat.ID, user_id, []int{*newMessage.ThreadRootID})
		if err != nil {
			logger.LogError(err.Error(), "message-app")
		} else {
			createdMessage.Thread = threads[*newMessage.ThreadRootID]
		}
	}

	return createdMessage, chat, replayed, nil
}
