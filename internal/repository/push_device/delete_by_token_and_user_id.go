package pushdevice

import (
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *PushDeviceRepo) DeleteByTokenAndUserID(token string, userID int) error {
	query := `DELETE FROM push_devices WHERE token = $1 AND user_id = $2`

	start := time.Now()
	_, err := r.db.Exec(query, token, userID)
	metrics.ObserveDB("push_device_delete_by_token_and_user_id", time.Since(start), err)
	if err == nil {
		r.cache.Bump(nil, "push", "user:"+strconv.Itoa(userID))
	}
	return err
}
