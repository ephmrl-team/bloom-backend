package message

import (
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
)

func (r *MessageRepo) GetByID(id int) (*domain.Message, error) {
	return cache.Remember(nil, r.cache, "message", "", "id:"+strconv.Itoa(id), cache.DefaultTTL, func() (*domain.Message, error) {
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
	FROM messages WHERE id = $1`

		start := time.Now()
		err := r.db.Get(&message, query, id)
		metrics.ObserveDB("message_get_by_id", time.Since(start), err)

		if err != nil {
			return nil, err
		}

		return &message, nil
	})
}
