package message

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/lib/pq"
)

func (r *MessageRepo) GetByIDs(ids []int) (map[int]*domain.Message, error) {
	result := make(map[int]*domain.Message, len(ids))
	if len(ids) == 0 {
		return result, nil
	}

	query := `SELECT
		id,
		version,
		ciphertext,
		nonce,
		salt,
		chat_id,
		reply_to,
		thread_root_id
	FROM messages WHERE id = ANY($1)`

	messages := make([]domain.Message, 0, len(ids))

	start := time.Now()
	err := r.db.Select(&messages, query, pq.Array(ids))
	metrics.ObserveDB("messages_get_by_ids", time.Since(start), err)
	if err != nil {
		return nil, err
	}

	for i := range messages {
		message := messages[i]
		result[message.ID] = &message
	}

	return result, nil
}
