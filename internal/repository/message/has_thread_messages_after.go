package message

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *MessageRepo) HasThreadMessagesAfter(chatID, rootID, afterID int) (bool, error) {
	var exists bool

	start := time.Now()

	err := r.db.Get(&exists, `
	SELECT EXISTS (
		SELECT 1
		FROM messages
		WHERE chat_id = $1 AND thread_root_id = $2 AND id > $3
	)
	`, chatID, rootID, afterID)

	duration := time.Since(start)

	metrics.ObserveDB("messages_has_thread_after", duration, err)

	return exists, err
}
