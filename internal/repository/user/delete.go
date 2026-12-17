package user

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *UserRepo) Delete(id int) error {
	query := `DELETE FROM users WHERE id = $1`

	start := time.Now()

	_, err := r.db.Exec(query, id)

	duration := time.Since(start)

	metrics.ObserveDB("user_delete", duration, err)

	if err != nil {
		return err
	}

	r.invalidateUsers()
	return nil
}
