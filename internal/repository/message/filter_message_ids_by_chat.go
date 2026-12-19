package message

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/lib/pq"
)

func (r *MessageRepo) FilterMessageIDsByChat(chatID, userID int, ids []int) ([]int, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	query := `
		SELECT id
		FROM messages
		WHERE chat_id = $1
			AND author_id IS DISTINCT FROM $2
			AND id = ANY($3)
			AND NOT EXISTS (
				SELECT 1 FROM message_deletions d
				WHERE d.message_id = messages.id AND (d.user_id = 0 OR d.user_id = $2)
			)
			AND NOT EXISTS (
				SELECT 1 FROM chat_deletions cd
				WHERE cd.chat_id = messages.chat_id AND cd.user_id = $2 AND messages.id <= cd.last_message_id
			)
		ORDER BY id ASC
	`

	start := time.Now()
	rows, err := r.db.Query(query, chatID, userID, pq.Array(ids))
	duration := time.Since(start)

	metrics.ObserveDB("messages_filter_ids_by_chat", duration, err)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]int, 0, len(ids))
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		result = append(result, id)
	}

	return result, rows.Err()
}
