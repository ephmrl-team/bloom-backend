package pushdevice

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/lib/pq"
)

func (r *PushDeviceRepo) GetByUserIDs(userIDs []int) ([]*domain.PushDevice, error) {
	devices := make([]*domain.PushDevice, 0)
	if len(userIDs) == 0 {
		return devices, nil
	}

	query := `
		SELECT id, user_id, token, platform, environment, session_id, created_at, updated_at
		FROM push_devices
		WHERE user_id = ANY($1)
	`

	start := time.Now()
	err := r.db.Select(&devices, query, pq.Array(userIDs))
	metrics.ObserveDB("push_device_get_by_user_ids", time.Since(start), err)
	return devices, err
}
