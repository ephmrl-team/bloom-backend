package userblock

import (
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
	"github.com/lib/pq"
)

type blockInfoRow struct {
	TargetID int `db:"target_id"`
	domain.UserBlockInfo
}

func (r *UserBlockRepo) GetBlockInfos(viewerID int, targetIDs []int) (map[int]*domain.UserBlockInfo, error) {
	if len(targetIDs) == 0 {
		return make(map[int]*domain.UserBlockInfo), nil
	}

	sorted := append([]int(nil), targetIDs...)
	sort.Ints(sorted)
	parts := make([]string, len(sorted))
	for i, id := range sorted {
		parts[i] = strconv.Itoa(id)
	}
	name := "infos:" + strconv.Itoa(viewerID) + ":" + strings.Join(parts, ",")

	result, err := cache.Remember(nil, r.cache, "block", "user:"+strconv.Itoa(viewerID), name, cache.DefaultTTL, func() (*map[int]*domain.UserBlockInfo, error) {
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

		infos := make(map[int]*domain.UserBlockInfo, len(rows))
		for i := range rows {
			info := rows[i].UserBlockInfo
			infos[rows[i].TargetID] = &info
		}
		return &infos, nil
	})
	if err != nil {
		return nil, err
	}
	return *result, nil
}
