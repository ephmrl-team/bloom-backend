package domain

import "time"

type ChatMuteState struct {
	ChatID    int       `db:"chat_id" json:"chat_id"`
	UserID    int       `db:"user_id" json:"user_id"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type ChatMuteInfo struct {
	IsMuted bool
}
