package message

import (
	"database/sql"
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
)

func (r *MessageRepo) GetChatReadInfo(chatID, userID int) (*domain.ChatReadInfo, error) {
	return cache.Remember(nil, r.cache, "chatdata", chatDataScope(chatID), "read_info:"+strconv.Itoa(userID), cache.DefaultTTL, func() (*domain.ChatReadInfo, error) {
		query := `
		SELECT
			s.last_read_message_id,
			s.last_read_at,
			(
				SELECT COUNT(*)
				FROM messages m
				WHERE m.chat_id = $1
					AND m.id > COALESCE(s.last_read_message_id, 0)
					AND m.author_id IS DISTINCT FROM $2
					AND NOT EXISTS (
						SELECT 1 FROM message_deletions d
						WHERE d.message_id = m.id AND (d.user_id = 0 OR d.user_id = $2)
					)
					AND NOT EXISTS (
						SELECT 1 FROM chat_deletions cd
						WHERE cd.chat_id = m.chat_id AND cd.user_id = $2 AND m.id <= cd.last_message_id
					)
			) AS unread_count
		FROM (VALUES ($1::int, $2::int)) AS p(chat_id, user_id)
		LEFT JOIN chat_read_state s
			ON s.chat_id = p.chat_id AND s.user_id = p.user_id
	`

		var lastReadMessageID sql.NullInt64
		var lastReadAt sql.NullTime
		var unreadCount int

		start := time.Now()
		err := r.db.QueryRow(query, chatID, userID).Scan(&lastReadMessageID, &lastReadAt, &unreadCount)
		duration := time.Since(start)

		metrics.ObserveDB("chat_read_state_get_info", duration, err)

		if err != nil {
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

		return info, nil
	})
}
