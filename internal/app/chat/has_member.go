package chat

import (
	"context"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

func (c *ChatApp) HasMember(ctx context.Context, chat *domain.Chat, memberID int) (bool, error) {
	for _, m := range chat.Members {
		if m.ID == memberID {
			return true, nil
		}
	}
	return false, nil
}
