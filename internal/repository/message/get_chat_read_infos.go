package message

import (
	"database/sql"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/lib/pq"
)

func (r *MessageRepo) GetChatReadInfos(chatIDs, userIDs []int) (map[[2]int]*domain.ChatReadInfo, error) {
	result := make(map[[2]int]*domain.ChatReadInfo, len(chatIDs))
	if len(chatIDs) == 0 {
		return result, nil
	}

	query := `
		SELECT
			p.chat_id,
			p.user_id,
			s.last_read_message_id,
			s.last_read_at,
			(
				SELECT COUNT(*)
				FROM messages m
				WHERE m.chat_id = p.chat_id
					AND m.id > COALESCE(s.last_read_message_id, 0)
					AND m.author_id IS DISTINCT FROM p.user_id
			) AS unread_count
		FROM unnest($1::int[], $2::int[]) AS p(chat_id, user_id)
		LEFT JOIN chat_read_state s
			ON s.chat_id = p.chat_id AND s.user_id = p.user_id
	`

	start := time.Now()
	rows, err := r.db.Query(query, pq.Array(chatIDs), pq.Array(userIDs))
	metrics.ObserveDB("chat_read_state_get_infos", time.Since(start), err)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var chatID, userID int
		var lastReadMessageID sql.NullInt64
		var lastReadAt sql.NullTime
		var unreadCount int

		if err := rows.Scan(&chatID, &userID, &lastReadMessageID, &lastReadAt, &unreadCount); err != nil {
			return nil, err
		}

		info := &domain.ChatReadInfo{
			UnreadCount: unreadCount,
		}

		if lastReadMessageID.Valid {
			id := int(lastReadMessageID.Int64)
			info.LastReadMessageID = &id
		}

		if lastReadAt.Valid {
			at := lastReadAt.Time
			info.LastReadAt = &at
		}

		result[[2]int{chatID, userID}] = info
	}

	return result, rows.Err()
}
