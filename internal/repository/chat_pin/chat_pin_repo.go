package chatpin

import (
	"github.com/jmoiron/sqlx"
)

type ChatPinRepo struct {
	db *sqlx.DB
}

func NewChatPinRepo(db *sqlx.DB) *ChatPinRepo {
	return &ChatPinRepo{db: db}
}
