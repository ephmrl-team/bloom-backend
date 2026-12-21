package chatmute

import (
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
	"github.com/lib/pq"
)

func (r *ChatMuteRepo) GetMutedUserIDs(chatID int, userIDs []int) ([]int, error) {
	if len(userIDs) == 0 {
		return []int{}, nil
	}

	sorted := append([]int(nil), userIDs...)
	sort.Ints(sorted)
	parts := make([]string, len(sorted))
	for i, id := range sorted {
		parts[i] = strconv.Itoa(id)
	}
	name := "users:" + strconv.Itoa(chatID) + ":" + strings.Join(parts, ",")

	result, err := cache.Remember(nil, r.cache, "mute", "chat:"+strconv.Itoa(chatID), name, cache.DefaultTTL, func() (*[]int, error) {
		mutedUserIDs := make([]int, 0)

		query := `
		SELECT user_id
		FROM chat_mute_state
		WHERE chat_id = $1
			AND user_id = ANY($2)
	`

		start := time.Now()
		err := r.db.Select(&mutedUserIDs, query, chatID, pq.Array(userIDs))
		metrics.ObserveDB("chat_mute_state_get_muted_user_ids", time.Since(start), err)
		if err != nil {
			return nil, err
		}
		return &mutedUserIDs, nil
	})
	if err != nil {
		return nil, err
	}
	return *result, nil
}
