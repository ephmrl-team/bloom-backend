package message

import (
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
)

func (r *MessageRepo) GetThreadLatestMessages(chatID, rootID, userID, count int) ([]*domain.Message, error) {
	name := "thread_messages_latest:" + strconv.Itoa(rootID) + ":" + strconv.Itoa(userID) + ":" + strconv.Itoa(count)
	messages, err := cache.Remember(nil, r.cache, "chatdata", chatDataScope(chatID), name, cache.DefaultTTL, func() (*[]*domain.Message, error) {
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
			AND NOT EXISTS (
				SELECT 1 FROM message_deletions d
				WHERE d.message_id = messages.id AND (d.user_id = 0 OR d.user_id = $3)
			)
			AND NOT EXISTS (
				SELECT 1 FROM chat_deletions cd
				WHERE cd.chat_id = messages.chat_id AND cd.user_id = $3 AND messages.id <= cd.last_message_id
			)
		ORDER BY id DESC
		LIMIT $4
	) AS latest
	ORDER BY id ASC
	`, chatID, rootID, userID, count)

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
		if err := rows.Err(); err != nil {
			return nil, err
		}

		return &messages, nil
	})
	if err != nil {
		return nil, err
	}
	return *messages, nil
}
