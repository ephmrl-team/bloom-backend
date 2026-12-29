package favorite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *FavoriteRepo) Create(ctx context.Context, favorite *domain.Favorite) (*domain.Favorite, error) {
	query := `
		INSERT INTO favorite_messages (
			id, user_id, source_message_id, source_chat_id, version,
			message_ciphertext, message_nonce, message_salt,
			message_key_ciphertext, message_key_nonce
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT DO NOTHING
		RETURNING id, user_id, source_message_id, source_chat_id, version,
			message_ciphertext, message_nonce, message_salt,
			message_key_ciphertext, message_key_nonce, created_at
	`

	var created domain.Favorite
	start := time.Now()
	err := r.db.QueryRowxContext(ctx, query,
		favorite.ID,
		favorite.UserID,
		favorite.SourceMessageID,
		favorite.SourceChatID,
		favorite.Version,
		favorite.MessageCiphertext,
		favorite.MessageNonce,
		favorite.MessageSalt,
		favorite.MessageKeyCiphertext,
		favorite.MessageKeyNonce,
	).StructScan(&created)
	metrics.ObserveDB("favorite_create", time.Since(start), err)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &created, nil
}
