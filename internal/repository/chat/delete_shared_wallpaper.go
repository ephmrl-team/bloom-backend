package chat

import (
	"database/sql"
	"errors"
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *ChatRepo) DeleteSharedWallpaper(chatID int) (*domain.MediaUploadRef, error) {
	start := time.Now()
	var ref domain.MediaUploadRef
	err := r.db.QueryRow(`
		DELETE FROM chat_wallpapers
		WHERE chat_id = $1
		RETURNING uploader_id, upload_id
	`, chatID).Scan(&ref.UserID, &ref.UploadID)
	metrics.ObserveDB("chat_delete_shared_wallpaper", time.Since(start), err)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	r.cache.Bump(nil, "chatdata", "chat:"+strconv.Itoa(chatID))
	return &ref, nil
}
