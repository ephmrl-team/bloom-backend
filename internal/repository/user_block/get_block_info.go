package userblock

import (
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
)

func (r *UserBlockRepo) GetBlockInfo(viewerID, targetID int) (*domain.UserBlockInfo, error) {
	name := "info:" + strconv.Itoa(viewerID) + ":" + strconv.Itoa(targetID)
	return cache.Remember(nil, r.cache, "block", "user:"+strconv.Itoa(viewerID), name, cache.DefaultTTL, func() (*domain.UserBlockInfo, error) {
		query := `
		SELECT
			EXISTS (SELECT 1 FROM user_blocks WHERE blocker_id = $1 AND blocked_id = $2) AS blocked_by_me,
			EXISTS (SELECT 1 FROM user_blocks WHERE blocker_id = $2 AND blocked_id = $1) AS blocked_by_peer
	`

		var info domain.UserBlockInfo
		start := time.Now()
		err := r.db.Get(&info, query, viewerID, targetID)
		metrics.ObserveDB("user_block_get_info", time.Since(start), err)
		if err != nil {
			return nil, err
		}
		return &info, nil
	})
}
