package chat

import (
	"encoding/json"
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *ChatRepo) UpdateChat(chat *domain.Chat) error {
	start := time.Now()
	var dbErr error

	if chat.Type == "group" {
		_, dbErr = r.db.Exec(`
			UPDATE chats
			SET title = $1
			WHERE id = $2
		`, chat.Title, chat.ID)
	} else {
		rawMembers := make([]domain.Member, len(chat.Members))

		for i, m := range chat.Members {
			rawMembers[i] = domain.Member{
				ID: m.ID,
			}
		}

		membersJSON, err := json.Marshal(rawMembers)
		if err != nil {
			return err
		}

		var handshakeJSON []byte
		if chat.Handshake != nil {
			var err error
			handshakeJSON, err = json.Marshal(chat.Handshake)
			if err != nil {
				return err
			}
		}

		_, dbErr = r.db.Exec(`
			UPDATE chats
			SET members = $1, handshake = $2
			WHERE id = $3
		`, membersJSON, handshakeJSON, chat.ID)
	}

	duration := time.Since(start)

	metrics.ObserveDB("chat_update", duration, dbErr)
	if dbErr == nil {
		r.cache.Bump(nil, "chat", "id:"+strconv.Itoa(chat.ID))
	}

	return dbErr
}
