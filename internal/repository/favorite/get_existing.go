package favorite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *FavoriteRepo) GetExisting(ctx context.Context, userID int, favoriteID string, sourceMessageID int) (*domain.Favorite, error) {
	query := `
		SELECT id, user_id, source_message_id, source_chat_id, version,
			message_ciphertext, message_nonce, message_salt,
			message_key_ciphertext, message_key_nonce, created_at
		FROM favorite_messages
		WHERE user_id = $1 AND (id = $2::uuid OR source_message_id = $3)
		ORDER BY (id = $2::uuid) DESC
		LIMIT 1
	`

	var favorite domain.Favorite
	start := time.Now()
	err := r.db.QueryRowxContext(ctx, query, userID, favoriteID, sourceMessageID).StructScan(&favorite)
	metrics.ObserveDB("favorite_get_existing", time.Since(start), err)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &favorite, nil
}
