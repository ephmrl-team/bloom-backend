package domain

import "time"

type ChatDeletion struct {
	ChatID        int       `db:"chat_id" json:"chat_id"`
	UserID        int       `db:"user_id" json:"-"`
	LastMessageID int       `db:"last_message_id" json:"-"`
	ForEveryone   bool      `db:"for_everyone" json:"for_everyone"`
	DeletedAt     time.Time `db:"deleted_at" json:"deleted_at"`
}
