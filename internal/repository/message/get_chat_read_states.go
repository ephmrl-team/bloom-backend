package message

import (
	"database/sql"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/lib/pq"
)

func (r *MessageRepo) GetChatReadStates(chatIDs, userIDs []int) (map[[2]int]*domain.ChatReadInfo, error) {
	result := make(map[[2]int]*domain.ChatReadInfo, len(chatIDs))
	count := len(chatIDs)
	if len(userIDs) < count {
		count = len(userIDs)
	}
	if count == 0 {
		return result, nil
	}

	query := `
		SELECT
			p.chat_id,
			p.user_id,
			s.last_read_message_id,
			s.last_read_at
		FROM unnest($1::int[], $2::int[]) AS p(chat_id, user_id)
		LEFT JOIN chat_read_state s
			ON s.chat_id = p.chat_id AND s.user_id = p.user_id
	`

	start := time.Now()
	rows, err := r.db.Query(query, pq.Array(chatIDs[:count]), pq.Array(userIDs[:count]))
	metrics.ObserveDB("chat_read_state_get_states", time.Since(start), err)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var chatID, userID int
		var lastReadMessageID sql.NullInt64
		var lastReadAt sql.NullTime

		if err := rows.Scan(&chatID, &userID, &lastReadMessageID, &lastReadAt); err != nil {
			return nil, err
		}

		info := &domain.ChatReadInfo{}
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
