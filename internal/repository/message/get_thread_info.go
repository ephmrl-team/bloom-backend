package message

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/lib/pq"
)

func (r *MessageRepo) GetThreadInfo(chatID int, rootIDs []int) (map[int]*domain.ThreadInfo, error) {
	if len(rootIDs) == 0 {
		return map[int]*domain.ThreadInfo{}, nil
	}

	start := time.Now()

	rows, err := r.db.Query(`
	SELECT
		thread_root_id,
		COUNT(*),
		MAX(id)
	FROM messages
	WHERE chat_id = $1 AND thread_root_id = ANY($2)
	GROUP BY thread_root_id
	`, chatID, pq.Array(rootIDs))

	duration := time.Since(start)

	metrics.ObserveDB("messages_get_thread_info", duration, err)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	threads := make(map[int]*domain.ThreadInfo, len(rootIDs))
	for rows.Next() {
		var thread domain.ThreadInfo
		err := rows.Scan(
			&thread.RootID,
			&thread.ReplyCount,
			&thread.LastReplyID,
		)
		if err != nil {
			return nil, err
		}
		threads[thread.RootID] = &thread
	}

	return threads, rows.Err()
}
