package user

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
)

func (r *UserRepo) GetByUsername(username string) (*domain.User, error) {
	return cache.Remember(nil, r.cache, "user", userUsernameScope(username), "user", cache.DefaultTTL, func() (*domain.User, error) {
		var user domain.User

		query := `SELECT id, public_id, auth_lookup_id, username, display_name, description, avatar, avatar_thumbhash, ml_kem_public_key, ecdh_public_key, ed_public_key, date, banned_at FROM users WHERE username = $1`

		start := time.Now()
		err := r.db.Get(&user, query, username)
		metrics.ObserveDB("user_get_by_username", time.Since(start), err)

		if err != nil {
			return nil, err
		}

		return &user, nil
	})
}
