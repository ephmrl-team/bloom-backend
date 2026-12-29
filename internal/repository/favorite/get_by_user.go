package favorite

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *FavoriteRepo) GetByUser(ctx context.Context, userID int, beforeCreatedAt *time.Time, beforeID string, limit int) ([]domain.Favorite, error) {
	favorites := make([]domain.Favorite, 0)

	start := time.Now()
	var err error
	if beforeCreatedAt != nil {
		query := `
			SELECT id, user_id, source_message_id, source_chat_id, version,
				message_ciphertext, message_nonce, message_salt,
				message_key_ciphertext, message_key_nonce, created_at
			FROM favorite_messages
			WHERE user_id = $1 AND (created_at, id) < ($2, $3::uuid)
			ORDER BY created_at DESC, id DESC
			LIMIT $4
		`
		err = r.db.SelectContext(ctx, &favorites, query, userID, *beforeCreatedAt, beforeID, limit)
	} else {
		query := `
			SELECT id, user_id, source_message_id, source_chat_id, version,
				message_ciphertext, message_nonce, message_salt,
				message_key_ciphertext, message_key_nonce, created_at
			FROM favorite_messages
			WHERE user_id = $1
			ORDER BY created_at DESC, id DESC
			LIMIT $2
		`
		err = r.db.SelectContext(ctx, &favorites, query, userID, limit)
	}
	metrics.ObserveDB("favorite_get_by_user", time.Since(start), err)
	if err != nil {
		return nil, err
	}
	return favorites, nil
}
