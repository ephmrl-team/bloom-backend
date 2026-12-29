package favorite

import (
	"context"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/google/uuid"
)

func (a *FavoriteApp) Delete(ctx context.Context, userID int, favoriteID string) error {
	if _, err := uuid.Parse(favoriteID); err != nil {
		return domain.InvalidData("invalid favorite id")
	}
	deleted, err := a.favorites.Delete(ctx, favoriteID, userID)
	if err != nil {
		return domain.Failed("failed to delete favorite")
	}
	if !deleted {
		return domain.NotFound("favorite not found")
	}
	return nil
}
