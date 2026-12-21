package pushdevice

import (
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/lib/pq"
)

func (r *PushDeviceRepo) DeleteByTokens(tokens []string) error {
	if len(tokens) == 0 {
		return nil
	}

	query := `DELETE FROM push_devices WHERE token = ANY($1) RETURNING user_id`

	start := time.Now()
	userIDs := []int{}
	err := r.db.Select(&userIDs, query, pq.Array(tokens))
	metrics.ObserveDB("push_device_delete_by_tokens", time.Since(start), err)
	if err == nil {
		scopes := make([]string, 0, len(userIDs))
		seen := make(map[int]bool, len(userIDs))
		for _, userID := range userIDs {
			if seen[userID] {
				continue
			}
			seen[userID] = true
			scopes = append(scopes, "user:"+strconv.Itoa(userID))
		}
		r.cache.BumpMany(nil, "push", scopes)
	}
	return err
}
