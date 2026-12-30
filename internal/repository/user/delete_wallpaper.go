package user

import (
	"database/sql"
	"errors"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *UserRepo) DeleteWallpaper(userID int) (*domain.MediaUploadRef, error) {
	start := time.Now()
	var ref domain.MediaUploadRef
	err := r.db.QueryRow(`
		DELETE FROM user_wallpapers
		WHERE user_id = $1
		RETURNING uploader_id, upload_id
	`, userID).Scan(&ref.UserID, &ref.UploadID)
	metrics.ObserveDB("user_delete_wallpaper", time.Since(start), err)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &ref, nil
}
