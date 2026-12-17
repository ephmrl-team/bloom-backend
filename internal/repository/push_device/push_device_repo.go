package pushdevice

import (
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
	"github.com/jmoiron/sqlx"
)

type PushDeviceRepo struct {
	db    *sqlx.DB
	cache *cache.Client
}

func NewPushDeviceRepo(db *sqlx.DB, cache *cache.Client) *PushDeviceRepo {
	return &PushDeviceRepo{db: db, cache: cache}
}
