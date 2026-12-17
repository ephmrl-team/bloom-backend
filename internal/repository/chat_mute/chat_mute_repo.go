package chatmute

import (
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
	"github.com/jmoiron/sqlx"
)

type ChatMuteRepo struct {
	db    *sqlx.DB
	cache *cache.Client
}

func NewChatMuteRepo(db *sqlx.DB, cache *cache.Client) *ChatMuteRepo {
	return &ChatMuteRepo{db: db, cache: cache}
}
