package userblock

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *UserBlockRepo) GetBlockedUsers(blockerID int) ([]domain.User, error) {
	query := `
		SELECT
			u.id,
			u.public_id,
			u.auth_lookup_id,
			u.username,
			u.display_name,
			u.description,
			u.avatar,
			u.avatar_thumbhash,
			u.ml_kem_public_key,
			u.ecdh_public_key,
			u.ed_public_key,
			u.date,
			u.banned_at
		FROM user_blocks ub
		JOIN users u ON u.id = ub.blocked_id
		WHERE ub.blocker_id = $1
		ORDER BY ub.created_at DESC
	`

	users := []domain.User{}
	start := time.Now()
	err := r.db.Select(&users, query, blockerID)
	metrics.ObserveDB("user_block_get_blocked_users", time.Since(start), err)
	if err != nil {
		return nil, err
	}
	return users, nil
}
