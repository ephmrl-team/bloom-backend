package media

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

func (r *MediaRepo) Reserve(ctx context.Context, p *domain.MediaReserveParams) (*domain.MediaReserveResult, error) {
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

	var existing struct {
		ID        int64     `db:"id"`
		UploadKey string    `db:"upload_key"`
		Size      int64     `db:"size"`
		ExpiresAt time.Time `db:"expires_at"`
	}
	err = tx.GetContext(ctx, &existing, `
		SELECT id, upload_key, size, expires_at
		FROM media_uploads
		WHERE user_id = $1
			AND content_key = $2
			AND status = 'pending'
			AND expires_at > $3
		ORDER BY id DESC
		LIMIT 1
	`, p.UserID, p.ContentKey, p.Now)
	if err == nil {
		if existing.Size != p.Size {
			return nil, domain.ErrMediaKeyConflict
		}

		if _, err := tx.ExecContext(ctx, `
			UPDATE media_uploads
			SET expires_at = $1
			WHERE id = $2
		`, p.ExpiresAt, existing.ID); err != nil {
			return nil, err
		}

		if err := tx.Commit(); err != nil {
			return nil, err
		}

		return &domain.MediaReserveResult{
			ID:        existing.ID,
			UploadKey: existing.UploadKey,
			Size:      existing.Size,
			ExpiresAt: p.ExpiresAt,
			Reused:    true,
		}, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	var pendingBytes int64
	var pendingCount int
	if err := tx.QueryRowxContext(ctx, `
		SELECT COALESCE(SUM(size), 0), COUNT(*)
		FROM media_uploads
		WHERE user_id = $1
			AND status = 'pending'
			AND expires_at > $2
	`, p.UserID, p.Now).Scan(&pendingBytes, &pendingCount); err != nil {
		return nil, err
	}

	if pendingCount >= p.MaxPending {
		return nil, domain.ErrMediaTooManyPending
	}

	var hourCount int
	if err := tx.GetContext(ctx, &hourCount, `
		SELECT COUNT(*)
		FROM media_uploads
		WHERE user_id = $1
			AND created_at > $2
	`, p.UserID, p.Now.Add(-time.Hour)); err != nil {
		return nil, err
	}

	var dayCount int
	if err := tx.GetContext(ctx, &dayCount, `
		SELECT COUNT(*)
		FROM media_uploads
		WHERE user_id = $1
			AND created_at > $2
	`, p.UserID, p.Now.Add(-24*time.Hour)); err != nil {
		return nil, err
	}

	if hourCount >= p.PresignPerHour || dayCount >= p.PresignPerDay {
		return nil, domain.ErrMediaRateLimited
	}

	if totalUsed+pendingBytes+p.Size > p.TotalLimit {
		return nil, domain.ErrMediaTotalQuotaExceeded
	}

	day := dateOnly(p.Now)

	var dailyUsed int64
	err = tx.GetContext(ctx, &dailyUsed, `
		SELECT bytes
		FROM media_daily_quotas
		WHERE user_id = $1
			AND day = $2
	`, p.UserID, day)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if errors.Is(err, sql.ErrNoRows) {
		dailyUsed = 0
	}

	var dailyPending int64
	if err := tx.GetContext(ctx, &dailyPending, `
		SELECT COALESCE(SUM(size), 0)
		FROM media_uploads
		WHERE user_id = $1
			AND status = 'pending'
			AND expires_at > $2
			AND day = $3
	`, p.UserID, p.Now, day); err != nil {
		return nil, err
	}

	if dailyUsed+dailyPending+p.Size > p.DailyLimit {
		return nil, domain.ErrMediaDailyQuotaExceeded
	}

	var id int64
	if err := tx.GetContext(ctx, &id, `
		INSERT INTO media_uploads (user_id, content_key, upload_key, size, status, day, created_at, expires_at)
		VALUES ($1, $2, $3, $4, 'pending', $5, $6, $7)
		RETURNING id
	`, p.UserID, p.ContentKey, p.UploadKey, p.Size, day, p.Now, p.ExpiresAt); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &domain.MediaReserveResult{
		ID:        id,
		UploadKey: p.UploadKey,
		Size:      p.Size,
		ExpiresAt: p.ExpiresAt,
	}, nil
}
