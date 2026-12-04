package message

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *MessageRepo) GetThreadLatestMessages(chatID, rootID, count int) ([]*domain.Message, error) {
	start := time.Now()

	rows, err := r.db.Query(`
	SELECT
		id,
		version,
		ciphertext,
		nonce,
		salt,
		chat_id,
		reply_to,
		thread_root_id
	FROM (
		SELECT
			id,
			version,
			ciphertext,
			nonce,
			salt,
			chat_id,
			reply_to,
			thread_root_id
		FROM messages
		WHERE chat_id = $1 AND thread_root_id = $2
		ORDER BY id DESC
		LIMIT $3
	) AS latest
	ORDER BY id ASC
	`, chatID, rootID, count)

	duration := time.Since(start)

	metrics.ObserveDB("messages_get_thread_latest", duration, err)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	messages := make([]*domain.Message, 0)
	for rows.Next() {
		var message domain.Message
		err := rows.Scan(
			&message.ID,
			&message.Version,
			&message.Ciphertext,
			&message.Nonce,
			&message.Salt,
			&message.ChatID,
			&message.ReplyTo,
			&message.ThreadRootID,
		)
		if err != nil {
			return nil, err
		}
		messages = append(messages, &message)
	}

	return messages, rows.Err()
}
