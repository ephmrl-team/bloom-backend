package media

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

func (r *MediaRepo) StartDelete(ctx context.Context, userID int, uploadID int64) (*domain.MediaDeleteState, error) {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var state domain.MediaDeleteState
	err = tx.GetContext(ctx, &state, `
		SELECT id, user_id, upload_key, status
		FROM media_uploads
		WHERE id = $1
			AND user_id = $2
		FOR UPDATE
	`, uploadID, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrMediaUploadNotFound
	}
	if err != nil {
		return nil, err
	}

	switch state.Status {
	case "deleted":
		if err := tx.Commit(); err != nil {
			return nil, err
		}

		return &state, nil
	case "confirmed":
		if _, err := tx.ExecContext(ctx, `
			UPDATE media_uploads
			SET status = 'deleting'
			WHERE id = $1
		`, state.ID); err != nil {
			return nil, err
		}

		state.Status = "deleting"
	case "deleting":
	default:
		return nil, domain.ErrMediaUploadNotFound
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &state, nil
}

func (r *MediaRepo) FinalizeDelete(ctx context.Context, userID int, uploadID int64, now time.Time) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO media_user_quotas (user_id)
		VALUES ($1)
		ON CONFLICT (user_id) DO NOTHING
	`, userID); err != nil {
		return err
	}

	var totalUsed int64
	if err := tx.GetContext(ctx, &totalUsed, `
		SELECT total_bytes
		FROM media_user_quotas
		WHERE user_id = $1
		FOR UPDATE
	`, userID); err != nil {
		return err
	}

	var upload struct {
		ID           int64  `db:"id"`
		Status       string `db:"status"`
		ChargedBytes int64  `db:"charged_bytes"`
	}
	err = tx.GetContext(ctx, &upload, `
		SELECT id, status, charged_bytes
		FROM media_uploads
		WHERE id = $1
			AND user_id = $2
		FOR UPDATE
	`, uploadID, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ErrMediaUploadNotFound
	}
	if err != nil {
		return err
	}

	if upload.Status == "deleted" {
		if err := tx.Commit(); err != nil {
			return err
		}

		return nil
	}
	if upload.Status != "deleting" {
		return domain.ErrMediaUploadNotFound
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE media_uploads
		SET status = 'deleted',
			deleted_at = $1
		WHERE id = $2
	`, now, upload.ID); err != nil {
		return err
	}

	newTotal := totalUsed - upload.ChargedBytes
	if newTotal < 0 {
		newTotal = 0
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE media_user_quotas
		SET total_bytes = $1,
			updated_at = $2
		WHERE user_id = $3
	`, newTotal, now, userID); err != nil {
		return err
	}

	return tx.Commit()
}

func (r *MediaRepo) ListDeleting(ctx context.Context, afterID int64, limit int) ([]domain.MediaDeletingUpload, error) {
	var items []domain.MediaDeletingUpload
	err := r.db.SelectContext(ctx, &items, `
		SELECT id, user_id, upload_key
		FROM media_uploads
		WHERE status = 'deleting'
			AND id > $1
		ORDER BY id ASC
		LIMIT $2
	`, afterID, limit)
	if err != nil {
		return nil, err
	}

	return items, nil
}
