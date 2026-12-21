package message

import (
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
)

func (r *MessageRepo) GetByID(id, userID int) (*domain.Message, error) {
	scope := "id:" + strconv.Itoa(id)
	name := "user:" + strconv.Itoa(userID)
	return cache.Remember(nil, r.cache, "message", scope, name, cache.DefaultTTL, func() (*domain.Message, error) {
		var message domain.Message

		query := `SELECT
		id,
		version,
		ciphertext,
		nonce,
		salt,
		chat_id,
		reply_to,
		thread_root_id
	FROM messages
	WHERE id = $1
		AND NOT EXISTS (
			SELECT 1 FROM message_deletions d
			WHERE d.message_id = messages.id AND (d.user_id = 0 OR d.user_id = $2)
		)
		AND NOT EXISTS (
			SELECT 1 FROM chat_deletions cd
			WHERE cd.chat_id = messages.chat_id AND cd.user_id = $2 AND messages.id <= cd.last_message_id
		)`

		start := time.Now()
		err := r.db.Get(&message, query, id, userID)
		metrics.ObserveDB("message_get_by_id", time.Since(start), err)

		if err != nil {
			return nil, err
		}

		return &message, nil
	})
}
