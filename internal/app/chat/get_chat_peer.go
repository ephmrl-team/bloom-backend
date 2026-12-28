package chat

import (
	"context"
	"database/sql"
	"errors"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (c *ChatApp) GetChatPeer(ctx context.Context, user_id, chatID int) (int, error) {
	members, err := c.chats.GetMembership(chatID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, domain.NotFound("chat not found")
		}
		logger.LogError(err.Error(), "chat-app")
		return 0, domain.Failed("failed to get chat")
	}

	isMember := false
	peerID := 0
	for _, member := range members {
		if member.ID == user_id {
			isMember = true
			continue
		}
		if peerID == 0 {
			peerID = member.ID
		}
	}
	if !isMember || peerID == 0 {
		return 0, domain.NotFound("chat not found")
	}

	return peerID, nil
}
