package message

import (
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
	"github.com/lib/pq"
)

func (r *MessageRepo) GetThreadInfo(chatID, userID int, rootIDs []int) (map[int]*domain.ThreadInfo, error) {
	if len(rootIDs) == 0 {
		return map[int]*domain.ThreadInfo{}, nil
	}

	sorted := append([]int(nil), rootIDs...)
	sort.Ints(sorted)
	unique := make([]int, 0, len(sorted))
	for _, id := range sorted {
		if len(unique) == 0 || unique[len(unique)-1] != id {
			unique = append(unique, id)
		}
	}
	parts := make([]string, len(unique))
	for i, id := range unique {
		parts[i] = strconv.Itoa(id)
	}
	name := "threads:" + strconv.Itoa(userID) + ":" + strings.Join(parts, ",")

	threads, err := cache.Remember(nil, r.cache, "chatdata", chatDataScope(chatID), name, cache.DefaultTTL, func() (*map[int]*domain.ThreadInfo, error) {
		start := time.Now()

		rows, err := r.db.Query(`
	SELECT
		thread_root_id,
		COUNT(*),
		MAX(id)
	FROM messages
	WHERE chat_id = $1 AND thread_root_id = ANY($3)
		AND NOT EXISTS (
			SELECT 1 FROM message_deletions d
			WHERE d.message_id = messages.id AND (d.user_id = 0 OR d.user_id = $2)
		)
		AND NOT EXISTS (
			SELECT 1 FROM chat_deletions cd
			WHERE cd.chat_id = messages.chat_id AND cd.user_id = $2 AND messages.id <= cd.last_message_id
		)
	GROUP BY thread_root_id
	`, chatID, userID, pq.Array(rootIDs))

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

		if err := rows.Err(); err != nil {
			return nil, err
		}

		return &threads, nil
	})
	if err != nil {
		return nil, err
	}
	return *threads, nil
}
