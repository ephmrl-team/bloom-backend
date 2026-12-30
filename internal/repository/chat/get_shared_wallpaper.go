package chat

import (
	"database/sql"
	"errors"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *ChatRepo) GetSharedWallpaper(chatID int) (*domain.ChatWallpaper, error) {
	start := time.Now()
	var wallpaper domain.ChatWallpaper
	err := r.db.Get(&wallpaper, `
		SELECT chat_id, uploader_id, upload_id, payload, updated_at
		FROM chat_wallpapers
		WHERE chat_id = $1
	`, chatID)
	metrics.ObserveDB("chat_get_shared_wallpaper", time.Since(start), err)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &wallpaper, nil
}
