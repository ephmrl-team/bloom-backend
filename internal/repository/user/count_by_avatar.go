package user

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *UserRepo) CountByAvatar(filename string) (int, error) {
	query := `
		SELECT COUNT(*)
		FROM users
		WHERE avatar = $1
	`

	var count int

	start := time.Now()
	err := r.db.Get(&count, query, filename)
	metrics.ObserveDB("user_count_by_avatar", time.Since(start), err)

	if err != nil {
		return 0, err
	}

	return count, nil
}
