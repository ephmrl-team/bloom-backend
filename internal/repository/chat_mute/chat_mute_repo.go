package chatmute

import (
	"github.com/jmoiron/sqlx"
)

type ChatMuteRepo struct {
	db *sqlx.DB
}

func NewChatMuteRepo(db *sqlx.DB) *ChatMuteRepo {
	return &ChatMuteRepo{db: db}
}
