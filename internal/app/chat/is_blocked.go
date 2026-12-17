package chat

import "github.com/ephmrl-team/bloom-backend/internal/domain"

func (c *ChatApp) IsBlockedBetween(userA, userB int) (bool, error) {
	return c.blocks.IsBlockedBetween(userA, userB)
}

func (c *ChatApp) GetBlockInfo(viewerID, targetID int) (*domain.UserBlockInfo, error) {
	return c.blocks.GetBlockInfo(viewerID, targetID)
}

func (c *ChatApp) GetBlockedUserIDs(userA int, userIDs []int) (map[int]bool, error) {
	return c.blocks.GetBlockedIDs(userA, userIDs)
}
