package user

import (
	"database/sql"
	"errors"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *UserRepo) GetWallpaper(userID int) (*domain.ChatWallpaper, error) {
	start := time.Now()
	var wallpaper domain.ChatWallpaper
	err := r.db.Get(&wallpaper, `
		SELECT user_id, uploader_id, upload_id, payload, updated_at
		FROM user_wallpapers
		WHERE user_id = $1
	`, userID)
	metrics.ObserveDB("user_get_wallpaper", time.Since(start), err)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &wallpaper, nil
}
