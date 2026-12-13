package user

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/lib/pq"
)

func (r *UserRepo) GetUsersByPublicIDs(ids []string) ([]domain.User, error) {
	users := make([]domain.User, 0)

	query := `
		SELECT
			id,
			public_id,
			auth_lookup_id,
			username,
			display_name,
			description,
			ml_kem_public_key,
			ecdh_public_key,
			ed_public_key,
			date,
			banned_at
		FROM users
		WHERE public_id = ANY($1)
	`

	start := time.Now()

	err := r.db.Select(&users, query, pq.Array(ids))

	duration := time.Since(start)

	metrics.ObserveDB("user_get_by_public_ids", duration, err)

	if err != nil {
		return nil, err
	}

	return users, nil
}
