package media

import (
	"context"

	"github.com/ephmrl-team/bloom-backend/internal/bunny/objectstorage"
	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

const (
	defaultFilesLimit = 50
	maxFilesLimit     = 200
)

func (m *MediaApp) ListFiles(ctx context.Context, userID int, beforeID int64, limit int) (*domain.MediaFileList, error) {
	if beforeID < 0 {
		return nil, domain.InvalidData("invalid cursor")
	}
	if limit <= 0 {
		limit = defaultFilesLimit
	}
	if limit > maxFilesLimit {
		limit = maxFilesLimit
	}

	records, err := m.repo.ListFiles(ctx, userID, beforeID, limit+1)
	if err != nil {
		return nil, domain.Failed("failed to list files")
	}

	hasMore := len(records) > limit
	if hasMore {
		records = records[:limit]
	}

	items := make([]domain.MediaFile, 0, len(records))
	for i := range records {
		record := records[i]
		item := domain.MediaFile{
			ID:        record.ID,
			Key:       record.ContentKey,
			FileURL:   m.storage.PublicURL(objectstorage.MediaKey(record.UploadKey)),
			Size:      record.ActualSize,
			Meta:      record.Meta,
			CreatedAt: record.CreatedAt.UTC(),
		}
		if record.ConfirmedAt != nil {
			confirmedAt := record.ConfirmedAt.UTC()
			item.ConfirmedAt = &confirmedAt
		}

		items = append(items, item)
	}

	list := &domain.MediaFileList{
		Items:   items,
		HasMore: hasMore,
	}
	if hasMore && len(items) > 0 {
		list.NextCursor = items[len(items)-1].ID
	}

	return list, nil
}
