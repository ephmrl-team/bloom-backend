package media

import (
	"context"
	"database/sql"
	"errors"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

func (r *MediaRepo) GetUploadByID(ctx context.Context, userID int, uploadID int64) (*domain.MediaUploadRecord, error) {
	var rec domain.MediaUploadRecord
	err := r.db.GetContext(ctx, &rec, `
		SELECT id, user_id, content_key, upload_key, size, actual_size, charged_bytes, status, day, expires_at, created_at
		FROM media_uploads
		WHERE id = $1
			AND user_id = $2
	`, uploadID, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrMediaUploadNotFound
	}
	if err != nil {
		return nil, err
	}

	return &rec, nil
}
