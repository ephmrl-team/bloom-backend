package pushdevice

import (
	"database/sql"
	"errors"
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *PushDeviceRepo) Upsert(device *domain.PushDevice) error {
	start := time.Now()

	var oldUserID int
	err := r.db.Get(&oldUserID, `SELECT user_id FROM push_devices WHERE token = $1`, device.Token)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		metrics.ObserveDB("push_device_upsert", time.Since(start), err)
		return err
	}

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

	_, err = r.db.Exec(query, device.UserID, device.Token, device.Platform, device.Environment, device.SessionID, time.Now().UTC())
	metrics.ObserveDB("push_device_upsert", time.Since(start), err)
	if err == nil {
		scopes := []string{"user:" + strconv.Itoa(device.UserID)}
		if oldUserID != 0 && oldUserID != device.UserID {
			scopes = append(scopes, "user:"+strconv.Itoa(oldUserID))
		}
		r.cache.BumpMany(nil, "push", scopes)
	}
	return err
}
