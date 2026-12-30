package chat

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (c *ChatApp) DeleteChat(ctx context.Context, user_id, chatID int, forEveryone bool) (*domain.ChatDeletion, *domain.Chat, []int, error) {
	chat, err := c.GetChatByID(ctx, user_id, chatID)
	if err != nil {
		return nil, nil, nil, err
	}

	if !forEveryone {
		deletion, refs, err := c.chats.DeleteForUser(chat.ID, user_id)
		if err != nil {
			logger.LogError(err.Error(), "chat-app")
			return nil, nil, nil, domain.Failed("failed to delete chat")
		}
		if c.uploads != nil {
			c.uploads.DeleteUploads(ctx, refs)
		}

		return deletion, chat, nil, nil
	}

	recipientIDs := make([]int, 0)
	if other := c.GetOtherMember(chat, user_id); other != nil {
		recipientIDs = append(recipientIDs, other.ID)
	}

	refs, err := c.chats.Delete(chat.ID)
	if err != nil {
		logger.LogError(err.Error(), "chat-app")
		return nil, nil, nil, domain.Failed("failed to delete chat")
	}
	if c.uploads != nil {
		c.uploads.DeleteUploads(ctx, refs)
	}

	return &domain.ChatDeletion{
		ChatID:      chat.ID,
		ForEveryone: true,
		DeletedAt:   time.Now().UTC(),
	}, chat, recipientIDs, nil
}
