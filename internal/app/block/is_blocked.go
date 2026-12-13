package block

import "github.com/ephmrl-team/bloom-backend/internal/domain"

func (a *BlockApp) IsBlockedBetween(userA, userB int) (bool, error) {
	return a.blocks.IsBlockedBetween(userA, userB)
}

func (a *BlockApp) GetBlockInfo(viewerID, targetID int) (*domain.UserBlockInfo, error) {
	return a.blocks.GetBlockInfo(viewerID, targetID)
}
