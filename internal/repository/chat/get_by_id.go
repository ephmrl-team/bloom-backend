package chat

import (
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
)

func (r *ChatRepo) GetByID(id int) (*domain.Chat, error) {
	row, err := cache.Remember(nil, r.cache, "chat", "id:"+strconv.Itoa(id), "chat", cache.DefaultTTL, func() (*cachedChatRow, error) {
		query := `SELECT id, members, handshake, type, title, created_at FROM chats WHERE id=$1`

		var row cachedChatRow
		var titlePtr *string
		var membersJSON []byte
		var handshakeJSON []byte

		start := time.Now()
		err := r.db.QueryRow(query, id).Scan(&row.ID, &membersJSON, &handshakeJSON, &row.Type, &titlePtr, &row.CreatedAt)
		metrics.ObserveDB("chat_get_by_id", time.Since(start), err)

		if err != nil {
			return nil, err
		}

		if titlePtr != nil {
			row.Title = *titlePtr
		}
		row.Members = membersJSON
		row.Handshake = handshakeJSON
		return &row, nil
	})
	if err != nil {
		return nil, err
	}

	chat := domain.Chat{
		ID:        row.ID,
		Type:      row.Type,
		Title:     row.Title,
		CreatedAt: row.CreatedAt,
	}

	if chat.Type == "private" {
		if err := r.resolveMembers(row.Members, row.Handshake, &chat); err != nil {
			return nil, err
		}
	}

	return &chat, nil
}
