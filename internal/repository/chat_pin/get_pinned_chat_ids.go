package chatpin

import (
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
	"github.com/lib/pq"
)

func (r *ChatPinRepo) GetPinnedChatIDs(userID int, chatIDs []int) (map[int]bool, error) {
	if len(chatIDs) == 0 {
		return make(map[int]bool), nil
	}

	sorted := append([]int(nil), chatIDs...)
	sort.Ints(sorted)
	parts := make([]string, len(sorted))
	for i, id := range sorted {
		parts[i] = strconv.Itoa(id)
	}
	name := "chats:" + strconv.Itoa(userID) + ":" + strings.Join(parts, ",")

	result, err := cache.Remember(nil, r.cache, "pin", "user:"+strconv.Itoa(userID), name, cache.DefaultTTL, func() (*map[int]bool, error) {
		query := `
		SELECT chat_id
		FROM chat_pin_state
		WHERE user_id = $1
			AND chat_id = ANY($2)
	`

		ids := make([]int, 0, len(chatIDs))
		start := time.Now()
		err := r.db.Select(&ids, query, userID, pq.Array(chatIDs))
		metrics.ObserveDB("chat_pin_state_get_pinned_chat_ids", time.Since(start), err)
		if err != nil {
			return nil, err
		}

		pinned := make(map[int]bool, len(ids))
		for _, id := range ids {
			pinned[id] = true
		}
		return &pinned, nil
	})
	if err != nil {
		return nil, err
	}
	return *result, nil
}
