package media

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

func (r *MediaRepo) Confirm(
	ctx context.Context,
	p *domain.MediaConfirmParams,
	copyFn func() error,
) (*domain.MediaConfirmResult, error) {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO media_user_quotas (user_id)
		VALUES ($1)
		ON CONFLICT (user_id) DO NOTHING
	`, p.UserID); err != nil {
		return nil, err
	}

	var totalUsed int64
	if err := tx.GetContext(ctx, &totalUsed, `
		SELECT total_bytes
		FROM media_user_quotas
		WHERE user_id = $1
		FOR UPDATE
	`, p.UserID); err != nil {
		return nil, err
	}

	var upload struct {
		ID           int64     `db:"id"`
		Size         int64     `db:"size"`
		ActualSize   int64     `db:"actual_size"`
		ChargedBytes int64     `db:"charged_bytes"`
		Status       string    `db:"status"`
		Day          time.Time `db:"day"`
		ExpiresAt    time.Time `db:"expires_at"`
	}
	err = tx.GetContext(ctx, &upload, `
		SELECT id, size, actual_size, charged_bytes, status, day, expires_at
		FROM media_uploads
		WHERE id = $1
		FOR UPDATE
	`, p.UploadID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrMediaUploadNotFound
	}
	if err != nil {
		return nil, err
	}

	if upload.Status == "confirmed" {
		if err := tx.Commit(); err != nil {
			return nil, err
		}

		return &domain.MediaConfirmResult{
			ChargedBytes: upload.ChargedBytes,
			ActualSize:   upload.ActualSize,
		}, nil
	}

	if upload.Status != "pending" {
		return nil, domain.ErrMediaUploadExpired
	}

	if !upload.ExpiresAt.After(p.Now) {
		if _, err := tx.ExecContext(ctx, `
			UPDATE media_uploads
			SET status = 'expired'
			WHERE id = $1
				AND status = 'pending'
		`, upload.ID); err != nil {
			return nil, err
		}

		if err := tx.Commit(); err != nil {
			return nil, err
		}

		return nil, domain.ErrMediaUploadExpired
	}

	var claimed string
	err = tx.GetContext(ctx, &claimed, `
		INSERT INTO media_blobs (content_key, size, created_at)
		VALUES ($1, $2, $3)
		ON CONFLICT (content_key) DO NOTHING
		RETURNING content_key
	`, p.ContentKey, p.ActualSize, p.Now)
	if errors.Is(err, sql.ErrNoRows) {
		var blobSize int64
		if err := tx.GetContext(ctx, &blobSize, `
			SELECT size
			FROM media_blobs
			WHERE content_key = $1
		`, p.ContentKey); err != nil {
			return nil, err
		}

		if blobSize != p.ActualSize {
			return nil, domain.ErrMediaKeyConflict
		}

		if _, err := tx.ExecContext(ctx, `
			UPDATE media_uploads
			SET status = 'confirmed',
				actual_size = $1,
				charged_bytes = 0,
				confirmed_at = $2
			WHERE id = $3
		`, p.ActualSize, p.Now, upload.ID); err != nil {
			return nil, err
		}

		if err := tx.Commit(); err != nil {
			return nil, err
		}

		return &domain.MediaConfirmResult{
			ChargedBytes: 0,
			ActualSize:   p.ActualSize,
		}, nil
	}
	if err != nil {
		return nil, err
	}

	var pendingOtherTotal int64
	if err := tx.GetContext(ctx, &pendingOtherTotal, `
		SELECT COALESCE(SUM(size), 0)
		FROM media_uploads
		WHERE user_id = $1
			AND status = 'pending'
			AND expires_at > $2
			AND id <> $3
	`, p.UserID, p.Now, upload.ID); err != nil {
		return nil, err
	}

	if totalUsed+pendingOtherTotal+p.ActualSize > p.TotalLimit {
		return nil, domain.ErrMediaTotalQuotaExceeded
	}

	var dailyUsed int64
	err = tx.GetContext(ctx, &dailyUsed, `
		SELECT bytes
		FROM media_daily_quotas
		WHERE user_id = $1
			AND day = $2
	`, p.UserID, upload.Day)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if errors.Is(err, sql.ErrNoRows) {
		dailyUsed = 0
	}

	var pendingOtherDaily int64
	if err := tx.GetContext(ctx, &pendingOtherDaily, `
		SELECT COALESCE(SUM(size), 0)
		FROM media_uploads
		WHERE user_id = $1
			AND status = 'pending'
			AND expires_at > $2
			AND day = $3
			AND id <> $4
	`, p.UserID, p.Now, upload.Day, upload.ID); err != nil {
		return nil, err
	}

	if dailyUsed+pendingOtherDaily+p.ActualSize > p.DailyLimit {
		return nil, domain.ErrMediaDailyQuotaExceeded
	}

	if copyFn != nil {
		if err := copyFn(); err != nil {
			return nil, err
		}
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE media_user_quotas
		SET total_bytes = total_bytes + $1,
			updated_at = $2
		WHERE user_id = $3
	`, p.ActualSize, p.Now, p.UserID); err != nil {
		return nil, err
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO media_daily_quotas (user_id, day, bytes)
		VALUES ($1, $2, $3)
		ON CONFLICT (user_id, day) DO UPDATE
		SET bytes = media_daily_quotas.bytes + EXCLUDED.bytes
	`, p.UserID, upload.Day, p.ActualSize); err != nil {
		return nil, err
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE media_uploads
		SET status = 'confirmed',
			actual_size = $1,
			charged_bytes = $1,
			confirmed_at = $2
		WHERE id = $3
	`, p.ActualSize, p.Now, upload.ID); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &domain.MediaConfirmResult{
		ChargedBytes: p.ActualSize,
		ActualSize:   p.ActualSize,
	}, nil
}
