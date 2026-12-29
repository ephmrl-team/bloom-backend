package favorite

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *FavoriteRepo) Delete(ctx context.Context, favoriteID string, userID int) (bool, error) {
	query := `DELETE FROM favorite_messages WHERE id = $1::uuid AND user_id = $2`

	start := time.Now()
	result, err := r.db.ExecContext(ctx, query, favoriteID, userID)
	metrics.ObserveDB("favorite_delete", time.Since(start), err)
	if err != nil {
		return false, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	return affected > 0, nil
}
