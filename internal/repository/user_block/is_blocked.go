package userblock

import (
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
)

func (r *UserBlockRepo) IsBlockedBetween(userA, userB int) (bool, error) {
	first, second := userA, userB
	if first > second {
		first, second = second, first
	}
	name := "between:" + strconv.Itoa(first) + ":" + strconv.Itoa(second)

	blocked, err := cache.Remember(nil, r.cache, "block", "user:"+strconv.Itoa(first), name, cache.DefaultTTL, func() (*bool, error) {
		query := `
		SELECT EXISTS (
			SELECT 1 FROM user_blocks
			WHERE (blocker_id = $1 AND blocked_id = $2)
			   OR (blocker_id = $2 AND blocked_id = $1)
		)
	`

		var blocked bool
		start := time.Now()
		err := r.db.QueryRow(query, userA, userB).Scan(&blocked)
		metrics.ObserveDB("user_block_is_blocked", time.Since(start), err)
		if err != nil {
			return nil, err
		}
		return &blocked, nil
	})
	if err != nil {
		return false, err
	}
	return *blocked, nil
}
