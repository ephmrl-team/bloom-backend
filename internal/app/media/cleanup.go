package media

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/bunny/objectstorage"
)

func (m *MediaApp) CleanupExpired(ctx context.Context) {
	now := time.Now().UTC()

	for {
		expired, err := m.repo.ListExpired(ctx, now, cleanupBatchSize)
		if err != nil || len(expired) == 0 {
			return
		}

		for _, item := range expired {
			uploadKey, err := m.repo.ExpireByID(ctx, item.ID, now)
			if err != nil || uploadKey == "" {
				continue
			}

			_ = m.storage.Delete(uploadKey)
		}

		if len(expired) < cleanupBatchSize {
			return
		}
	}
}

func (m *MediaApp) CleanupDeleting(ctx context.Context) {
	now := time.Now().UTC()
	afterID := int64(0)

	for {
		items, err := m.repo.ListDeleting(ctx, afterID, cleanupBatchSize)
		if err != nil || len(items) == 0 {
			return
		}

		for i := range items {
			item := items[i]
			afterID = item.ID

			finalKey := objectstorage.MediaKey(item.UploadKey)
			if err := m.storage.Delete(finalKey); err != nil {
				continue
			}

			_ = m.repo.FinalizeDelete(ctx, item.UserID, item.ID, now)
		}

		if len(items) < cleanupBatchSize {
			return
		}
	}
}
