package chat

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/lib/pq"
)

func (r *ChatRepo) GetSharedWallpapers(chatIDs []int) (map[int]*domain.ChatWallpaper, error) {
	result := make(map[int]*domain.ChatWallpaper)
	if len(chatIDs) == 0 {
		return result, nil
	}

	start := time.Now()
	var items []domain.ChatWallpaper
	err := r.db.Select(&items, `
		SELECT chat_id, uploader_id, upload_id, payload, updated_at
		FROM chat_wallpapers
		WHERE chat_id = ANY($1)
	`, pq.Array(chatIDs))
	metrics.ObserveDB("chat_get_shared_wallpapers", time.Since(start), err)
	if err != nil {
		return nil, err
	}

	for i := range items {
		item := items[i]
		result[item.ChatID] = &item
	}
	return result, nil
}
