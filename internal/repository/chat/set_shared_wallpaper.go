package chat

import (
	"database/sql"
	"errors"
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *ChatRepo) SetSharedWallpaper(chatID, uploaderID int, uploadID int64, payload string, updatedAt time.Time) (*domain.ChatWallpaper, *domain.MediaUploadRef, error) {
	start := time.Now()
	tx, err := r.db.Beginx()
	if err != nil {
		metrics.ObserveDB("chat_set_shared_wallpaper", time.Since(start), err)
		return nil, nil, err
	}
	defer tx.Rollback()

	var oldRef *domain.MediaUploadRef
	var old struct {
		UploaderID int   `db:"uploader_id"`
		UploadID   int64 `db:"upload_id"`
	}
	err = tx.Get(&old, `SELECT uploader_id, upload_id FROM chat_wallpapers WHERE chat_id = $1 FOR UPDATE`, chatID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		metrics.ObserveDB("chat_set_shared_wallpaper", time.Since(start), err)
		return nil, nil, err
	}
	if err == nil {
		oldRef = &domain.MediaUploadRef{UploadID: old.UploadID, UserID: old.UploaderID}
	}

	var row domain.ChatWallpaper
	err = tx.Get(&row, `
		INSERT INTO chat_wallpapers (chat_id, uploader_id, upload_id, payload, updated_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (chat_id) DO UPDATE SET
			uploader_id = excluded.uploader_id,
			upload_id = excluded.upload_id,
			payload = excluded.payload,
			updated_at = excluded.updated_at
		RETURNING chat_id, uploader_id, upload_id, payload, updated_at
	`, chatID, uploaderID, uploadID, payload, updatedAt)
	if err != nil {
		metrics.ObserveDB("chat_set_shared_wallpaper", time.Since(start), err)
		return nil, nil, err
	}
	if err := tx.Commit(); err != nil {
		metrics.ObserveDB("chat_set_shared_wallpaper", time.Since(start), err)
		return nil, nil, err
	}
	metrics.ObserveDB("chat_set_shared_wallpaper", time.Since(start), nil)
	r.cache.Bump(nil, "chatdata", "chat:"+strconv.Itoa(chatID))
	return &row, oldRef, nil
}
