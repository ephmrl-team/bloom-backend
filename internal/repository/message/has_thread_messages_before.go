package message

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *MessageRepo) HasThreadMessagesBefore(chatID, rootID, beforeID int) (bool, error) {
	var exists bool

	start := time.Now()

	err := r.db.Get(&exists, `
	SELECT EXISTS (
		SELECT 1
		FROM messages
		WHERE chat_id = $1 AND thread_root_id = $2 AND id < $3
	)
	`, chatID, rootID, beforeID)

	duration := time.Since(start)

	metrics.ObserveDB("messages_has_thread_before", duration, err)

	return exists, err
}
