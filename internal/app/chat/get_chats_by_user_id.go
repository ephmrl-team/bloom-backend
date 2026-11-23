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
		lastReadMessage, err := c.messages.GetChatLastReadMessage(chats[chat].ID)
		if err != nil {
			continue
		}
		chats[chat].LastReadMessage = lastReadMessage
	}

	return chats, nil
}
