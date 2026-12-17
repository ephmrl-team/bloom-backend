package chat

import (
	"encoding/json"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *ChatRepo) GetWithUsers(id int, recipient int) (*domain.Chat, error) {
	var chat domain.Chat
	var membersJSON []byte
	var handshakeJSON []byte

	query := `
	SELECT id, members, handshake, created_at
	FROM chats
	WHERE EXISTS (
		SELECT 1
		FROM jsonb_array_elements(members) m
		WHERE (m->>'id')::int = $1
	)
	AND EXISTS (
		SELECT 1
		FROM jsonb_array_elements(members) m
		WHERE (m->>'id')::int = $2
	);
	`

	start := time.Now()

	err := r.db.QueryRow(query, id, recipient).Scan(&chat.ID, &membersJSON, &handshakeJSON, &chat.CreatedAt)

	duration := time.Since(start)

	metrics.ObserveDB("chat_get_with_both_users", duration, err)

	if err != nil {
		return nil, err
	}

	var rawMembers []domain.Member
	if err := json.Unmarshal(membersJSON, &rawMembers); err != nil {
		return nil, err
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

	return &chat, nil
}
