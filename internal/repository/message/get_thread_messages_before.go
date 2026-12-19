package message

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *MessageRepo) GetThreadMessagesBefore(chatID, rootID, userID, beforeID, count int) ([]*domain.Message, error) {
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
	FROM messages
	WHERE chat_id = $1 AND thread_root_id = $2 AND id < $3
		AND NOT EXISTS (
			SELECT 1 FROM message_deletions d
			WHERE d.message_id = messages.id AND (d.user_id = 0 OR d.user_id = $4)
		)
		AND NOT EXISTS (
			SELECT 1 FROM chat_deletions cd
			WHERE cd.chat_id = messages.chat_id AND cd.user_id = $4 AND messages.id <= cd.last_message_id
		)
	ORDER BY id DESC
	LIMIT $5
	`, chatID, rootID, beforeID, userID, count)

	duration := time.Since(start)

	metrics.ObserveDB("messages_get_thread_before", duration, err)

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
