package favorite

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

type FavoriteApp interface {
	Create(ctx context.Context, userID int, favorite *domain.Favorite) (*domain.Favorite, error)
	List(ctx context.Context, userID int, beforeCreatedAt *time.Time, beforeID string, limit int) (*domain.FavoriteList, error)
	Delete(ctx context.Context, userID int, favoriteID string) error
}
