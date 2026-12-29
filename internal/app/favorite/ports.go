package favorite

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

type FavoriteRepo interface {
	Create(ctx context.Context, favorite *domain.Favorite) (*domain.Favorite, error)
	GetExisting(ctx context.Context, userID int, favoriteID string, sourceMessageID int) (*domain.Favorite, error)
	GetByUser(ctx context.Context, userID int, beforeCreatedAt *time.Time, beforeID string, limit int) ([]domain.Favorite, error)
	Delete(ctx context.Context, favoriteID string, userID int) (bool, error)
}
