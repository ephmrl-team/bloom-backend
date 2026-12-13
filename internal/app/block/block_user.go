package block

import (
	"context"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

func (a *BlockApp) BlockUser(ctx context.Context, blockerID int, targetPublicID string) (*domain.UserBlockState, int, error) {
	target, err := a.users.GetByPublicID(targetPublicID)
	if err != nil {
		return nil, 0, domain.NotFound("user not found")
	}
	if target.ID == blockerID {
		return nil, 0, domain.InvalidRequest("cannot block yourself")
	}
	if err := a.blocks.Upsert(blockerID, target.ID); err != nil {
		return nil, 0, domain.Failed("failed to block user")
	}
	return &domain.UserBlockState{UserID: target.PublicID, IsBlocked: true}, target.ID, nil
}
