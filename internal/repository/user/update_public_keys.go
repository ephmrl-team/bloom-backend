package user

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *UserRepo) UpdatePublicKeys(userID int, kyber, ecdh, ed string) error {
	query := `
        UPDATE users
        SET ml_kem_public_key = $1,
            ecdh_public_key = $2,
            ed_public_key = $3
        WHERE id = $4
        RETURNING id, public_id, auth_lookup_id, username
    `

	start := time.Now()

	var updated domain.User
	err := r.db.Get(&updated, query, kyber, ecdh, ed, userID)

	duration := time.Since(start)

	metrics.ObserveDB("user_update_public_keys", duration, err)

	if err != nil {
		return err
	}

	r.bumpUser(nil, &updated)
	return nil
}
