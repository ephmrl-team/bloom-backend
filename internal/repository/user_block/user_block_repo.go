package userblock

import (
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
	"github.com/jmoiron/sqlx"
)

type UserBlockRepo struct {
	db    *sqlx.DB
	cache *cache.Client
}

func NewUserBlockRepo(db *sqlx.DB, cache *cache.Client) *UserBlockRepo {
	return &UserBlockRepo{db: db, cache: cache}
}
