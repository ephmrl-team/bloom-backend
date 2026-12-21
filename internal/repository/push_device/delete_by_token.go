package pushdevice

import (
	"database/sql"
	"errors"
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *PushDeviceRepo) DeleteByToken(token string) error {
	query := `DELETE FROM push_devices WHERE token = $1 RETURNING user_id`

	start := time.Now()
	var userID int
	err := r.db.Get(&userID, query, token)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	metrics.ObserveDB("push_device_delete_by_token", time.Since(start), err)
	if err == nil && userID != 0 {
		r.cache.Bump(nil, "push", "user:"+strconv.Itoa(userID))
	}
	return err
}
