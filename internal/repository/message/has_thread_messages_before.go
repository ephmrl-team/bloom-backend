package message

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *MessageRepo) HasThreadMessagesBefore(chatID, rootID, userID, beforeID int) (bool, error) {
	var exists bool

	start := time.Now()

	err := r.db.Get(&exists, `
	SELECT EXISTS (
		SELECT 1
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
	)
	`, chatID, rootID, beforeID, userID)

	duration := time.Since(start)

	metrics.ObserveDB("messages_has_thread_before", duration, err)

	return exists, err
}
