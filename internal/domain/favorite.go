package domain

import "time"

const (
	FavoriteVersion           = "bloom:favorite:v1"
	MaxFavoriteCiphertextSize = 192 << 10
	DefaultFavoritesPageSize  = 50
	MaxFavoritesPageSize      = 100
)

type Favorite struct {
	ID                   string    `db:"id" json:"id"`
	UserID               int       `db:"user_id" json:"-"`
	SourceMessageID      int       `db:"source_message_id" json:"source_message_id"`
	SourceChatID         int       `db:"source_chat_id" json:"source_chat_id"`
	Version              string    `db:"version" json:"version"`
	MessageCiphertext    string    `db:"message_ciphertext" json:"message_ciphertext"`
	MessageNonce         string    `db:"message_nonce" json:"message_nonce"`
	MessageSalt          string    `db:"message_salt" json:"message_salt"`
	MessageKeyCiphertext string    `db:"message_key_ciphertext" json:"message_key_ciphertext"`
	MessageKeyNonce      string    `db:"message_key_nonce" json:"message_key_nonce"`
	CreatedAt            time.Time `db:"created_at" json:"created_at"`
}

type FavoriteList struct {
	Favorites []Favorite `json:"favorites"`
	HasMore   bool       `json:"has_more"`
}
