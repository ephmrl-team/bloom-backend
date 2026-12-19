package message

import (
	"database/sql"
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
	"github.com/lib/pq"
)

func (r *MessageRepo) GetChatReadInfos(chatIDs, userIDs []int) (map[[2]int]*domain.ChatReadInfo, error) {
	result := make(map[[2]int]*domain.ChatReadInfo, len(chatIDs))
	count := len(chatIDs)
	if len(userIDs) < count {
		count = len(userIDs)
	}
	if count == 0 {
		return result, nil
	}

	pairs := make([][2]int, 0, count)
	seenPair := make(map[[2]int]bool, count)
	chatScopeIDs := make([]int, 0, count)
	seenChat := make(map[int]bool, count)
	for i := 0; i < count; i++ {
		pair := [2]int{chatIDs[i], userIDs[i]}
		if !seenPair[pair] {
			seenPair[pair] = true
			pairs = append(pairs, pair)
		}
		if !seenChat[pair[0]] {
			seenChat[pair[0]] = true
			chatScopeIDs = append(chatScopeIDs, pair[0])
		}
	}

	scopes := make([]string, len(chatScopeIDs))
	for i, chatID := range chatScopeIDs {
		scopes[i] = chatDataScope(chatID)
	}

	versions, err := r.cache.Versions(nil, "chatdata", scopes)
	if err != nil {
		return r.getChatReadInfosFromDB(chatIDs, userIDs)
	}

	keys := make([]string, len(pairs))
	for i, pair := range pairs {
		scope := chatDataScope(pair[0])
		keys[i] = r.cache.Key("chatdata", scope, "read_info:"+strconv.Itoa(pair[1]), versions[scope])
	}

	raw, hits, err := r.cache.GetMany(nil, keys)
	if err != nil {
		return r.getChatReadInfosFromDB(chatIDs, userIDs)
	}

	missing := make([][2]int, 0)
	for i, pair := range pairs {
		if hits[i] {
			if info, err := cache.Decode[domain.ChatReadInfo](raw[i]); err == nil {
				result[pair] = &info
				continue
			}
		}
		missing = append(missing, pair)
	}

	if len(missing) == 0 {
		return result, nil
	}

	missingChats := make([]int, len(missing))
	missingUsers := make([]int, len(missing))
	for i, pair := range missing {
		missingChats[i] = pair[0]
		missingUsers[i] = pair[1]
	}

	fetched, err := r.getChatReadInfosFromDB(missingChats, missingUsers)
	if err != nil {
		return nil, err
	}

	items := make(map[string]any, len(fetched))
	for pair, info := range fetched {
		result[pair] = info
		if info == nil {
			continue
		}
		scope := chatDataScope(pair[0])
		items[r.cache.Key("chatdata", scope, "read_info:"+strconv.Itoa(pair[1]), versions[scope])] = info
	}
	if err := r.cache.SetMany(nil, items, cache.DefaultTTL); err != nil {
		metrics.ObserveCache("chat_read_infos_set", err)
	}

	return result, nil
}

func (r *MessageRepo) getChatReadInfosFromDB(chatIDs, userIDs []int) (map[[2]int]*domain.ChatReadInfo, error) {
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
					AND NOT EXISTS (
						SELECT 1 FROM message_deletions d
						WHERE d.message_id = m.id AND (d.user_id = 0 OR d.user_id = p.user_id)
					)
					AND NOT EXISTS (
						SELECT 1 FROM chat_deletions cd
						WHERE cd.chat_id = m.chat_id AND cd.user_id = p.user_id AND m.id <= cd.last_message_id
					)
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
