package userblock

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/lib/pq"
)

func (r *UserBlockRepo) GetBlockedIDs(userA int, targetIDs []int) (map[int]bool, error) {
	result := make(map[int]bool, len(targetIDs))
	if len(targetIDs) == 0 {
		return result, nil
	}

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

	for _, id := range ids {
		result[id] = true
	}

	return result, nil
}
