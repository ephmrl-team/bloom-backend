package user

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
	"github.com/lib/pq"
)

func (r *UserRepo) GetUsersByPublicIDs(ids []string) ([]domain.User, error) {
	if len(ids) == 0 {
		return []domain.User{}, nil
	}

	unique := make([]string, 0, len(ids))
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			unique = append(unique, id)
		}
	}

	version, err := r.cache.Version(nil, "user", "")
	if err != nil {
		return r.getUsersByPublicIDsFromDB(unique)
	}

	keys := make([]string, len(unique))
	for i, id := range unique {
		keys[i] = r.cache.Key("user", "", "public:"+id, version)
	}

	raw, hits, err := r.cache.GetMany(nil, keys)
	if err != nil {
		return r.getUsersByPublicIDsFromDB(unique)
	}

	users := make([]domain.User, 0, len(unique))
	missing := make([]string, 0)
	for i, id := range unique {
		if hits[i] {
			if user, err := cache.Decode[domain.User](raw[i]); err == nil {
				users = append(users, user)
				continue
			}
		}
		missing = append(missing, id)
	}

	if len(missing) == 0 {
		return users, nil
	}

	fetched, err := r.getUsersByPublicIDsFromDB(missing)
	if err != nil {
		return nil, err
	}
	users = append(users, fetched...)

	if len(fetched) > 0 {
		items := make(map[string]any, len(fetched))
		for _, user := range fetched {
			items[r.cache.Key("user", "", "public:"+user.PublicID, version)] = user
		}
		if err := r.cache.SetMany(nil, items, cache.DefaultTTL); err != nil {
			metrics.ObserveCache("user_get_by_public_ids_set", err)
		}
	}

	return users, nil
}

func (r *UserRepo) getUsersByPublicIDsFromDB(ids []string) ([]domain.User, error) {
	users := make([]domain.User, 0)

	query := `
		SELECT
			id,
			public_id,
			auth_lookup_id,
			username,
			display_name,
			description,
			avatar,
			avatar_thumbhash,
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
	metrics.ObserveDB("user_get_by_public_ids", time.Since(start), err)
	if err != nil {
		return nil, err
	}

	return users, nil
}
