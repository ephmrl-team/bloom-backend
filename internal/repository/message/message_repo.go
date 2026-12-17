package message

import (
	"strconv"

	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
	"github.com/jmoiron/sqlx"
)

type MessageRepo struct {
	db    *sqlx.DB
	cache *cache.Client
}

func NewMessageRepo(db *sqlx.DB, cache *cache.Client) *MessageRepo {
	return &MessageRepo{db: db, cache: cache}
}

func chatDataScope(chatID int) string {
	return "chat:" + strconv.Itoa(chatID)
}

func (r *MessageRepo) bumpChatData(chatID int) {
	r.cache.Bump(nil, "chatdata", chatDataScope(chatID))
}
