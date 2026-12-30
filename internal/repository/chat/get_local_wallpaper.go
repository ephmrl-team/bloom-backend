package chat

import (
	"database/sql"
	"errors"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *ChatRepo) GetLocalWallpaper(chatID, userID int) (*domain.ChatWallpaper, error) {
	start := time.Now()
	var wallpaper domain.ChatWallpaper
	err := r.db.Get(&wallpaper, `
		SELECT chat_id, user_id, uploader_id, upload_id, payload, updated_at
		FROM chat_local_wallpapers
		WHERE chat_id = $1
			AND user_id = $2
	`, chatID, userID)
	metrics.ObserveDB("chat_get_local_wallpaper", time.Since(start), err)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &wallpaper, nil
}
