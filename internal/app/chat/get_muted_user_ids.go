package chat

import (
	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (c *ChatApp) GetMutedUserIDs(chatID int, userIDs []int) ([]int, error) {
	mutedUserIDs, err := c.mutes.GetMutedUserIDs(chatID, userIDs)
	if err != nil {
		logger.LogError(err.Error(), "chat-app")
		return nil, domain.Failed("failed to get muted user ids")
	}

	return mutedUserIDs, nil
}
