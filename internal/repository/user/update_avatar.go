package user

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *UserRepo) UpdateAvatar(id int, filename string, thumbhash *string) (*domain.User, error) {
	query := `
		UPDATE users
		SET avatar = $1, avatar_thumbhash = $2
		WHERE id = $3
		RETURNING id, public_id, auth_lookup_id, username, display_name, description, avatar, avatar_thumbhash, ml_kem_public_key, ecdh_public_key, ed_public_key, date, banned_at
	`

	var user domain.User

	start := time.Now()
	err := r.db.Get(&user, query, filename, thumbhash, id)
	metrics.ObserveDB("user_update_avatar", time.Since(start), err)

	if err != nil {
		return nil, err
	}

	r.bumpUser(nil, &user)
	return &user, nil
}
