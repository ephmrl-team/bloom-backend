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
		deletion, err := c.chats.DeleteForUser(chat.ID, user_id)
		if err != nil {
			logger.LogError(err.Error(), "chat-app")
			return nil, nil, nil, domain.Failed("failed to delete chat")
		}

		return deletion, chat, nil, nil
	}

	recipientIDs := make([]int, 0)

	switch chat.Type {
	case "private":
		if other := c.GetOtherMember(chat, user_id); other != nil {
			recipientIDs = append(recipientIDs, other.ID)
		}
	case "group":
		member, err := c.GetGroupMember(ctx, user_id, chat.ID)
		if err != nil {
			return nil, nil, nil, err
		}
		if member.Role != "creator" {
			return nil, nil, nil, domain.Forbidden("only creator can delete chat for everyone")
		}

		members, err := c.GetGroupMembers(ctx, chat.ID)
		if err != nil {
			return nil, nil, nil, err
		}
		for i := range members {
			if members[i].MemberID != user_id {
				recipientIDs = append(recipientIDs, members[i].MemberID)
			}
		}
	}

	if err := c.chats.Delete(chat.ID); err != nil {
		logger.LogError(err.Error(), "chat-app")
		return nil, nil, nil, domain.Failed("failed to delete chat")
	}

	return &domain.ChatDeletion{
		ChatID:      chat.ID,
		ForEveryone: true,
		DeletedAt:   time.Now().UTC(),
	}, chat, recipientIDs, nil
}
