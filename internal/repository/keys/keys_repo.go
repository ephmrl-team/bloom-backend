package keys

import (
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
	"github.com/jmoiron/sqlx"
)

type KeysRepo struct {
	db    *sqlx.DB
	cache *cache.Client
}

func NewKeysRepo(db *sqlx.DB, cache *cache.Client) *KeysRepo {
	return &KeysRepo{db: db, cache: cache}
}
