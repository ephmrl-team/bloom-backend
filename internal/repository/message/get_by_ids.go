package message

import (
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
	"github.com/lib/pq"
)

func (r *MessageRepo) GetByIDs(ids []int, userID int) (map[int]*domain.Message, error) {
	result := make(map[int]*domain.Message, len(ids))
	if len(ids) == 0 {
		return result, nil
	}

	unique := make([]int, 0, len(ids))
	seen := make(map[int]bool, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			unique = append(unique, id)
		}
	}

	name := "user:" + strconv.Itoa(userID)
	scopes := make([]string, len(unique))
	for i, id := range unique {
		scopes[i] = "id:" + strconv.Itoa(id)
	}

	versions, err := r.cache.Versions(nil, "message", scopes)
	if err != nil {
		return r.getByIDsFromDB(unique, userID)
	}

	keys := make([]string, len(unique))
	for i, scope := range scopes {
		keys[i] = r.cache.Key("message", scope, name, versions[scope])
	}

	raw, hits, err := r.cache.GetMany(nil, keys)
	if err != nil {
		return r.getByIDsFromDB(unique, userID)
	}

	missing := make([]int, 0)
	for i, id := range unique {
		if hits[i] {
			if message, err := cache.Decode[domain.Message](raw[i]); err == nil {
				result[message.ID] = &message
				continue
			}
		}
		missing = append(missing, id)
	}

	if len(missing) == 0 {
		return result, nil
	}

	messages, err := r.getByIDsFromDB(missing, userID)
	if err != nil {
		return nil, err
	}

	items := make(map[string]any, len(messages))
	for id, message := range messages {
		result[id] = message
		scope := "id:" + strconv.Itoa(id)
		items[r.cache.Key("message", scope, name, versions[scope])] = message
	}
	if err := r.cache.SetMany(nil, items, cache.DefaultTTL); err != nil {
		metrics.ObserveCache("message_get_by_ids_set", err)
	}

	return result, nil
}

func (r *MessageRepo) getByIDsFromDB(ids []int, userID int) (map[int]*domain.Message, error) {
	result := make(map[int]*domain.Message, len(ids))

	query := `SELECT
		id,
		version,
		ciphertext,
		nonce,
		salt,
		chat_id,
		reply_to,
		thread_root_id
	FROM messages
	WHERE id = ANY($1)
		AND NOT EXISTS (
			SELECT 1 FROM message_deletions d
			WHERE d.message_id = messages.id AND (d.user_id = 0 OR d.user_id = $2)
		)
		AND NOT EXISTS (
			SELECT 1 FROM chat_deletions cd
			WHERE cd.chat_id = messages.chat_id AND cd.user_id = $2 AND messages.id <= cd.last_message_id
		)`

	messages := make([]domain.Message, 0, len(ids))

	start := time.Now()
	err := r.db.Select(&messages, query, pq.Array(ids), userID)
	metrics.ObserveDB("messages_get_by_ids", time.Since(start), err)
	if err != nil {
		return nil, err
	}

	for i := range messages {
		message := messages[i]
		result[message.ID] = &message
	}

	return result, nil
}
