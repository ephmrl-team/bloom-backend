package domain

import "time"

const (
	WallpaperScopeShared    = "shared"
	WallpaperScopeLocal     = "local"
	WallpaperScopeGlobal    = "global"
	MaxWallpaperPayloadSize = 16 << 10
)

type ChatWallpaper struct {
	ChatID     int       `db:"chat_id" json:"chat_id,omitempty"`
	UserID     int       `db:"user_id" json:"user_id,omitempty"`
	UploaderID int       `db:"uploader_id" json:"-"`
	UploadID   int64     `db:"upload_id" json:"-"`
	Payload    string    `db:"payload" json:"payload"`
	UpdatedAt  time.Time `db:"updated_at" json:"updated_at"`
}

type ChatWallpaperEvent struct {
	Type      string    `json:"type"`
	ChatID    int       `json:"chat_id"`
	Scope     string    `json:"scope"`
	Payload   string    `json:"payload,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
	Cleared   bool      `json:"cleared,omitempty"`
}
