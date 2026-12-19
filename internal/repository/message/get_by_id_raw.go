package message

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *MessageRepo) GetByIDRaw(id int) (*domain.Message, error) {
	var message domain.Message

	query := `SELECT
		id,
		version,
		ciphertext,
		nonce,
		salt,
		chat_id,
		author_id,
		reply_to,
		thread_root_id,
		client_message_id
	FROM messages WHERE id = $1`

	start := time.Now()
	err := r.db.Get(&message, query, id)
	metrics.ObserveDB("message_get_by_id_raw", time.Since(start), err)

	if err != nil {
		return nil, err
	}

	return &message, nil
}
