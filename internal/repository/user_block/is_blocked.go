package userblock

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *UserBlockRepo) IsBlockedBetween(userA, userB int) (bool, error) {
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
	return blocked, err
}
