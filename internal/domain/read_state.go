package domain

import "time"

type ChatReadState struct {
	ChatID            int       `db:"chat_id" json:"chat_id"`
	UserID            int       `db:"user_id" json:"user_id"`
	LastReadMessageID int       `db:"last_read_message_id" json:"last_read_message_id"`
	LastReadAt        time.Time `db:"last_read_at" json:"last_read_at"`
}

type ChatReadInfo struct {
	LastReadMessageID *int
	LastReadAt        *time.Time
	UnreadCount       int
}
