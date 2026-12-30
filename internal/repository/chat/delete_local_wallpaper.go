package chat

import (
	"database/sql"
	"errors"
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *ChatRepo) DeleteLocalWallpaper(chatID, userID int) (*domain.MediaUploadRef, error) {
	start := time.Now()
	var ref domain.MediaUploadRef
	err := r.db.QueryRow(`
		DELETE FROM chat_local_wallpapers
		WHERE chat_id = $1
			AND user_id = $2
		RETURNING uploader_id, upload_id
	`, chatID, userID).Scan(&ref.UserID, &ref.UploadID)
	metrics.ObserveDB("chat_delete_local_wallpaper", time.Since(start), err)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	r.cache.Bump(nil, "chatdata", "chat:"+strconv.Itoa(chatID))
	return &ref, nil
}
