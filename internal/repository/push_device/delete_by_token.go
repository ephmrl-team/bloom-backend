package pushdevice

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *PushDeviceRepo) DeleteByToken(token string) error {
	query := `DELETE FROM push_devices WHERE token = $1`

	start := time.Now()
	_, err := r.db.Exec(query, token)
	metrics.ObserveDB("push_device_delete_by_token", time.Since(start), err)
	if err == nil {
		r.cache.Bump(nil, "push", "")
	}
	return err
}
