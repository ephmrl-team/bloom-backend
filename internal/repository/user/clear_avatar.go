package user

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *UserRepo) ClearAvatar(id int) (*domain.User, error) {
	query := `
		UPDATE users
		SET avatar = NULL, avatar_thumbhash = NULL
		WHERE id = $1
		RETURNING id, public_id, auth_lookup_id, username, display_name, description, avatar, avatar_thumbhash, ml_kem_public_key, ecdh_public_key, ed_public_key, date, banned_at
	`

	var user domain.User

	start := time.Now()
	err := r.db.Get(&user, query, id)
	metrics.ObserveDB("user_clear_avatar", time.Since(start), err)

	if err != nil {
		return nil, err
	}

	r.bumpUser(nil, &user)
	return &user, nil
}
