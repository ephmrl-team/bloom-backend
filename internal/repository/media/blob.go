package media

import (
	"context"
	"database/sql"
	"errors"
)

func (r *MediaRepo) GetBlobSize(ctx context.Context, contentKey string) (int64, bool, error) {
	var size int64
	err := r.db.GetContext(ctx, &size, `
		SELECT size
		FROM media_blobs
		WHERE content_key = $1
	`, contentKey)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}

	return size, true, nil
}
