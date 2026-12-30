package user

import (
	"context"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (a *UserApp) DeleteAccount(ctx context.Context, userID int, publicID string) ([]int, []int, error) {
	deletedChatIDs, affectedPeerIDs, uploadRefs, err := a.users.DeleteAccount(ctx, userID)
	if err != nil {
		logger.LogError(err.Error(), "user-app")
		return nil, nil, domain.Failed("failed to delete account")
	}
	if a.mediaUploads != nil {
		a.mediaUploads.DeleteUploads(ctx, uploadRefs)
	}

	if a.presence != nil {
		if err := a.presence.Delete(userID); err != nil {
			logger.LogError(err.Error(), "user-app")
		}
	}
	if a.rdb != nil {
		if err := a.rdb.Del(context.Background(), "auth:challenge:"+publicID).Err(); err != nil {
			logger.LogError(err.Error(), "user-app")
		}
	}

	return deletedChatIDs, affectedPeerIDs, nil
}
