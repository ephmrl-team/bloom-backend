package favorite

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/google/uuid"
)

func (a *FavoriteApp) List(ctx context.Context, userID int, beforeCreatedAt *time.Time, beforeID string, limit int) (*domain.FavoriteList, error) {
	if (beforeCreatedAt == nil) != (beforeID == "") {
		return nil, domain.InvalidRequest("invalid cursor")
	}
	if beforeID != "" {
		if _, err := uuid.Parse(beforeID); err != nil {
			return nil, domain.InvalidData("invalid cursor")
		}
	}
	if limit < 0 {
		return nil, domain.InvalidData("invalid limit")
	}
	if limit == 0 {
		limit = domain.DefaultFavoritesPageSize
	}
	if limit > domain.MaxFavoritesPageSize {
		limit = domain.MaxFavoritesPageSize
	}

	favorites, err := a.favorites.GetByUser(ctx, userID, beforeCreatedAt, beforeID, limit+1)
	if err != nil {
		return nil, domain.Failed("failed to list favorites")
	}
	hasMore := len(favorites) > limit
	if hasMore {
		favorites = favorites[:limit]
	}
	if favorites == nil {
		favorites = []domain.Favorite{}
	}
	return &domain.FavoriteList{Favorites: favorites, HasMore: hasMore}, nil
}
