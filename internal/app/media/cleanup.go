package media

import (
	"context"
	"time"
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
