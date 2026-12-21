package userblock

import (
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
	"github.com/lib/pq"
)

func (r *UserBlockRepo) GetBlockedIDs(userA int, targetIDs []int) (map[int]bool, error) {
	if len(targetIDs) == 0 {
		return make(map[int]bool), nil
	}

	sorted := append([]int(nil), targetIDs...)
	sort.Ints(sorted)
	parts := make([]string, len(sorted))
	for i, id := range sorted {
		parts[i] = strconv.Itoa(id)
	}
	name := "blocked:" + strconv.Itoa(userA) + ":" + strings.Join(parts, ",")

	result, err := cache.Remember(nil, r.cache, "block", "user:"+strconv.Itoa(userA), name, cache.DefaultTTL, func() (*map[int]bool, error) {
		query := `
		SELECT t.target_id
		FROM unnest($2::int[]) AS t(target_id)
		WHERE EXISTS (
			SELECT 1 FROM user_blocks
			WHERE (blocker_id = $1 AND blocked_id = t.target_id)
			   OR (blocker_id = t.target_id AND blocked_id = $1)
		)
	`

		ids := make([]int, 0, len(targetIDs))
		start := time.Now()
		err := r.db.Select(&ids, query, userA, pq.Array(targetIDs))
		metrics.ObserveDB("user_block_get_blocked_ids", time.Since(start), err)
		if err != nil {
			return nil, err
		}

		blocked := make(map[int]bool, len(ids))
		for _, id := range ids {
			blocked[id] = true
		}
		return &blocked, nil
	})
	if err != nil {
		return nil, err
	}
	return *result, nil
}
