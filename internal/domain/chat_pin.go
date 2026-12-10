package domain

import "time"

type ChatPinState struct {
	ChatID    int       `db:"chat_id" json:"chat_id"`
	UserID    int       `db:"user_id" json:"user_id"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type ChatPinInfo struct {
	IsPinned bool
}
