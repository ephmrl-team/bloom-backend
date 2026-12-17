package user

import (
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
	"github.com/jmoiron/sqlx"
)

type UserRepo struct {
	db    *sqlx.DB
	cache *cache.Client
}

func NewUserRepo(db *sqlx.DB, cache *cache.Client) *UserRepo {
	return &UserRepo{db: db, cache: cache}
}

func (r *UserRepo) invalidateUsers() {
	r.cache.Bump(nil, "user", "")
}
