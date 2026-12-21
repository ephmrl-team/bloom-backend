package userblock

import (
	"strconv"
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
		r.cache.BumpMany(nil, "block", []string{"user:" + strconv.Itoa(blockerID), "user:" + strconv.Itoa(blockedID)})
	}
	return err
}
