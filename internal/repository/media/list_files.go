package media

import (
	"context"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

func (r *MediaRepo) ListFiles(ctx context.Context, userID int, beforeID int64, limit int) ([]domain.MediaFileRecord, error) {
	var items []domain.MediaFileRecord
	err := r.db.SelectContext(ctx, &items, `
		SELECT id, user_id, content_key, upload_key, actual_size, charged_bytes, status, meta, created_at, confirmed_at
		FROM media_uploads
		WHERE user_id = $1
			AND status = 'confirmed'
			AND ($2 = 0 OR id < $2)
		ORDER BY id DESC
		LIMIT $3
	`, userID, beforeID, limit)
	if err != nil {
		return nil, err
	}

	return items, nil
}
