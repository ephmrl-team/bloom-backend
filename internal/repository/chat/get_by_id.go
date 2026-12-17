package chat

import (
	"encoding/json"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *ChatRepo) GetByID(id int) (*domain.Chat, error) {
	var chat domain.Chat
	var membersJSON []byte
	var handshakeJSON []byte
	var titlePtr *string

	query := `SELECT id, members, handshake, type, title, created_at FROM chats WHERE id=$1`

	start := time.Now()

	err := r.db.QueryRow(query, id).Scan(&chat.ID, &membersJSON, &handshakeJSON, &chat.Type, &titlePtr, &chat.CreatedAt)

	duration := time.Since(start)

	metrics.ObserveDB("chat_get_by_id", duration, err)

	if err != nil {
		return nil, err
	}

	if titlePtr != nil {
		chat.Title = *titlePtr
	}

	if chat.Type == "private" {
		var rawMembers []domain.Member

		if len(membersJSON) > 0 {
			if err := json.Unmarshal(membersJSON, &rawMembers); err != nil {
				return nil, err
			}
		}

		chat.Members = make([]domain.User, 0, len(rawMembers))

		if len(rawMembers) > 0 {
			ids := make([]int, len(rawMembers))
			for i, m := range rawMembers {
				ids[i] = m.ID
			}

			users, err := r.userRepo.GetUsersByIDs(ids)
			if err != nil {
				return nil, err
			}

			usersByID := make(map[int]domain.User, len(users))
			for _, user := range users {
				usersByID[user.ID] = user
			}

			for _, m := range rawMembers {
				if user, ok := usersByID[m.ID]; ok {
					chat.Members = append(chat.Members, user)
				}
			}
		}

		if len(handshakeJSON) > 0 {
			var hs domain.Handshake
			if err := json.Unmarshal(handshakeJSON, &hs); err == nil {
				chat.Handshake = &hs
			}
		}
	}

	return &chat, nil
}
