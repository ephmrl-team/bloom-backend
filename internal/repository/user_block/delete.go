package userblock

import (
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *UserBlockRepo) Delete(blockerID, blockedID int) error {
	query := `DELETE FROM user_blocks WHERE blocker_id = $1 AND blocked_id = $2`

	start := time.Now()
	_, err := r.db.Exec(query, blockerID, blockedID)
	metrics.ObserveDB("user_block_delete", time.Since(start), err)
	if err == nil {
		r.cache.BumpMany(nil, "block", []string{"user:" + strconv.Itoa(blockerID), "user:" + strconv.Itoa(blockedID)})
	}
	return err
}
