package block

import "github.com/ephmrl-team/bloom-backend/internal/domain"

func (a *BlockApp) GetBlockedUsers(blockerID int) ([]domain.User, error) {
	users, err := a.blocks.GetBlockedUsers(blockerID)
	if err != nil {
		return nil, domain.Failed("failed to get blocked users")
	}
	return users, nil
}
