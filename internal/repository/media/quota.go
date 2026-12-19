package media

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

func (r *MediaRepo) GetQuota(ctx context.Context, userID int, now time.Time) (*domain.MediaQuotaSnapshot, error) {
	snap := &domain.MediaQuotaSnapshot{}

	err := r.db.GetContext(ctx, &snap.TotalUsed, `
		SELECT total_bytes
		FROM media_user_quotas
		WHERE user_id = $1
	`, userID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if errors.Is(err, sql.ErrNoRows) {
		snap.TotalUsed = 0
	}

	day := dateOnly(now)

	err = r.db.GetContext(ctx, &snap.DailyUsed, `
		SELECT bytes
		FROM media_daily_quotas
		WHERE user_id = $1
			AND day = $2
	`, userID, day)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if errors.Is(err, sql.ErrNoRows) {
		snap.DailyUsed = 0
	}

	if err := r.db.GetContext(ctx, &snap.TotalReserved, `
		SELECT COALESCE(SUM(size), 0)
		FROM media_uploads
		WHERE user_id = $1
			AND status = 'pending'
			AND expires_at > $2
	`, userID, now); err != nil {
		return nil, err
	}

	if err := r.db.GetContext(ctx, &snap.DailyReserved, `
		SELECT COALESCE(SUM(size), 0)
		FROM media_uploads
		WHERE user_id = $1
			AND status = 'pending'
			AND expires_at > $2
			AND day = $3
	`, userID, now, day); err != nil {
		return nil, err
	}

	if err := r.db.GetContext(ctx, &snap.Pending, `
		SELECT COUNT(*)
		FROM media_uploads
		WHERE user_id = $1
			AND status = 'pending'
			AND expires_at > $2
	`, userID, now); err != nil {
		return nil, err
	}

	return snap, nil
}
