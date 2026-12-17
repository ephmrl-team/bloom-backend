package pushdevice

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/lib/pq"
)

func (r *PushDeviceRepo) DeleteByTokens(tokens []string) error {
	if len(tokens) == 0 {
		return nil
	}

	query := `DELETE FROM push_devices WHERE token = ANY($1)`

	start := time.Now()
	_, err := r.db.Exec(query, pq.Array(tokens))
	metrics.ObserveDB("push_device_delete_by_tokens", time.Since(start), err)
	if err == nil {
		r.cache.Bump(nil, "push", "")
	}
	return err
}
