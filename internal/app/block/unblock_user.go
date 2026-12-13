package block

import (
	"context"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

func (a *BlockApp) UnblockUser(ctx context.Context, blockerID int, targetPublicID string) (*domain.UserBlockState, int, error) {
	target, err := a.users.GetByPublicID(targetPublicID)
	if err != nil {
		return nil, 0, domain.NotFound("user not found")
	}
	if err := a.blocks.Delete(blockerID, target.ID); err != nil {
		return nil, 0, domain.Failed("failed to unblock user")
	}
	return &domain.UserBlockState{UserID: target.PublicID, IsBlocked: false}, target.ID, nil
}
