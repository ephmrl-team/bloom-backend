package domain

import "time"

type MessageDeletion struct {
	ID          int       `db:"id" json:"id"`
	ChatID      int       `db:"chat_id" json:"chat_id"`
	MessageID   int       `db:"message_id" json:"message_id"`
	UserID      int       `db:"user_id" json:"-"`
	ForEveryone bool      `db:"for_everyone" json:"for_everyone"`
	DeletedAt   time.Time `db:"deleted_at" json:"deleted_at"`
}

type MessageDeletions struct {
	Deletions []*MessageDeletion `json:"deletions"`
	LastID    int                `json:"last_id"`
}
