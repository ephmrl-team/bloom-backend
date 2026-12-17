package chatpin

import (
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
	"github.com/jmoiron/sqlx"
)

type ChatPinRepo struct {
	db    *sqlx.DB
	cache *cache.Client
}

func NewChatPinRepo(db *sqlx.DB, cache *cache.Client) *ChatPinRepo {
	return &ChatPinRepo{db: db, cache: cache}
}
