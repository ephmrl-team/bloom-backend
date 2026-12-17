package chat

import (
	"encoding/json"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
	"github.com/jmoiron/sqlx"
)

type ChatRepo struct {
	db       *sqlx.DB
	userRepo UserRepo
	cache    *cache.Client
}

func NewChatRepo(db *sqlx.DB, userRepo UserRepo, cache *cache.Client) *ChatRepo {
	return &ChatRepo{db: db, userRepo: userRepo, cache: cache}
}

type cachedChatRow struct {
	ID        int       `json:"id"`
	Members   []byte    `json:"members"`
	Handshake []byte    `json:"handshake"`
	Type      string    `json:"type"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
}

func (r *ChatRepo) resolveMembers(membersJSON, handshakeJSON []byte, chat *domain.Chat) error {
	var rawMembers []domain.Member
	if len(membersJSON) > 0 {
		if err := json.Unmarshal(membersJSON, &rawMembers); err != nil {
			return err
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
			return err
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

	return nil
}
