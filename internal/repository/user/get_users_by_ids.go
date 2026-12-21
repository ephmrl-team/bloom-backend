package user

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
	"github.com/lib/pq"
)

func (r *UserRepo) GetUsersByIDs(ids []int) ([]domain.User, error) {
	if len(ids) == 0 {
		return []domain.User{}, nil
	}

	unique := make([]int, 0, len(ids))
	seen := make(map[int]bool, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			unique = append(unique, id)
		}
	}

	scopes := make([]string, len(unique))
	for i, id := range unique {
		scopes[i] = userIDScope(id)
	}

	versions, err := r.cache.Versions(nil, "user", scopes)
	if err != nil {
		return r.getUsersByIDsFromDB(unique)
	}

	keys := make([]string, len(unique))
	for i, scope := range scopes {
		keys[i] = r.cache.Key("user", scope, "user", versions[scope])
	}

	raw, hits, err := r.cache.GetMany(nil, keys)
	if err != nil {
		return r.getUsersByIDsFromDB(unique)
	}

	users := make([]domain.User, 0, len(unique))
	missing := make([]int, 0)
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

	fetched, err := r.getUsersByIDsFromDB(missing)
	if err != nil {
		return nil, err
	}
	users = append(users, fetched...)

	if len(fetched) > 0 {
		items := make(map[string]any, len(fetched))
		for _, user := range fetched {
			scope := userIDScope(user.ID)
			items[r.cache.Key("user", scope, "user", versions[scope])] = user
		}
		if err := r.cache.SetMany(nil, items, cache.DefaultTTL); err != nil {
			metrics.ObserveCache("user_get_by_ids_set", err)
		}
	}

	return users, nil
}

func (r *UserRepo) getUsersByIDsFromDB(ids []int) ([]domain.User, error) {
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
		WHERE id = ANY($1)
	`

	start := time.Now()
	err := r.db.Select(&users, query, pq.Array(ids))
	metrics.ObserveDB("user_get_by_ids", time.Since(start), err)
	if err != nil {
		return nil, err
	}

	return users, nil
}
