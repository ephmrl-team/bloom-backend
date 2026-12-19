package media

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

func (r *MediaRepo) ExpireUpload(ctx context.Context, uploadID int64) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE media_uploads
		SET status = 'expired'
		WHERE id = $1
			AND status = 'pending'
	`, uploadID)

	return err
}

func (r *MediaRepo) ListExpired(ctx context.Context, now time.Time, limit int) ([]domain.MediaExpiredUpload, error) {
	var items []domain.MediaExpiredUpload
	err := r.db.SelectContext(ctx, &items, `
		SELECT id, upload_key
		FROM media_uploads
		WHERE status = 'pending'
			AND expires_at <= $1
		ORDER BY id ASC
		LIMIT $2
	`, now, limit)
	if err != nil {
		return nil, err
	}

	return items, nil
}

func (r *MediaRepo) ExpireByID(ctx context.Context, id int64, now time.Time) (string, error) {
	var uploadKey string
	err := r.db.GetContext(ctx, &uploadKey, `
		UPDATE media_uploads
		SET status = 'expired'
		WHERE id = $1
			AND status = 'pending'
			AND expires_at <= $2
		RETURNING upload_key
	`, id, now)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}

	return uploadKey, nil
}
