package userblock

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *UserBlockRepo) Upsert(blockerID, blockedID int) error {
	query := `
		INSERT INTO user_blocks (blocker_id, blocked_id)
		VALUES ($1, $2)
		ON CONFLICT (blocker_id, blocked_id) DO NOTHING
	`

	start := time.Now()
	_, err := r.db.Exec(query, blockerID, blockedID)
	metrics.ObserveDB("user_block_upsert", time.Since(start), err)
	if err == nil {
		r.cache.Bump(nil, "block", "")
	}
	return err
}
