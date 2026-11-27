package chat

import (
	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (c *ChatApp) GetChatsByUserID(user_id int) ([]*domain.ChatWithLastMessage, error) {
	chats, err := c.chats.GetByUserID(user_id)
	if err != nil {
		logger.LogError(err.Error(), "chat-app")
		return nil, domain.Failed("failed to get chats")
	}

	if len(chats) == 0 {
		return nil, domain.NotFound("chats not found")
	}

	for chat := range chats {
		if chats[chat].Type != "private" {
			continue
		}

		readInfo, err := c.messages.GetChatReadInfo(chats[chat].ID, user_id)
		if err != nil {
			logger.LogError(err.Error(), "chat-app")
			continue
		}

		chats[chat].UnreadCount = readInfo.UnreadCount

		if readInfo.LastReadMessageID != nil {
			lastReadMessage, err := c.messages.GetByID(*readInfo.LastReadMessageID)
			if err != nil {
				logger.LogError(err.Error(), "chat-app")
				continue
			}
			chats[chat].LastReadMessage = lastReadMessage
		}
	}

	return chats, nil
}
