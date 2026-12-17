package pushdevice

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *PushDeviceRepo) Upsert(device *domain.PushDevice) error {
	query := `
		INSERT INTO push_devices (user_id, token, platform, environment, session_id, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (token) DO UPDATE SET
			user_id = EXCLUDED.user_id,
			platform = EXCLUDED.platform,
			environment = EXCLUDED.environment,
			session_id = EXCLUDED.session_id,
			updated_at = EXCLUDED.updated_at
	`

	start := time.Now()
	_, err := r.db.Exec(query, device.UserID, device.Token, device.Platform, device.Environment, device.SessionID, time.Now().UTC())
	metrics.ObserveDB("push_device_upsert", time.Since(start), err)
	if err == nil {
		r.cache.Bump(nil, "push", "")
	}
	return err
}
