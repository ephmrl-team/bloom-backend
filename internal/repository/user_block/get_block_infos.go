package userblock

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/lib/pq"
)

type blockInfoRow struct {
	TargetID int `db:"target_id"`
	domain.UserBlockInfo
}

func (r *UserBlockRepo) GetBlockInfos(viewerID int, targetIDs []int) (map[int]*domain.UserBlockInfo, error) {
	result := make(map[int]*domain.UserBlockInfo, len(targetIDs))
	if len(targetIDs) == 0 {
		return result, nil
	}

	query := `
		SELECT
			t.target_id,
			EXISTS (SELECT 1 FROM user_blocks WHERE blocker_id = $1 AND blocked_id = t.target_id) AS blocked_by_me,
			EXISTS (SELECT 1 FROM user_blocks WHERE blocker_id = t.target_id AND blocked_id = $1) AS blocked_by_peer
		FROM unnest($2::int[]) AS t(target_id)
	`

	rows := make([]blockInfoRow, 0, len(targetIDs))
	start := time.Now()
	err := r.db.Select(&rows, query, viewerID, pq.Array(targetIDs))
	metrics.ObserveDB("user_block_get_infos", time.Since(start), err)
	if err != nil {
		return nil, err
	}

	for i := range rows {
		info := rows[i].UserBlockInfo
		result[rows[i].TargetID] = &info
	}

	return result, nil
}
