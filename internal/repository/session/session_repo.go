package session

import (
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
	UserRepo "github.com/ephmrl-team/bloom-backend/internal/repository/user"
	"github.com/jmoiron/sqlx"
)

type SessionRepo struct {
	db    *sqlx.DB
	cache *cache.Client
}

func NewSessionRepo(db *sqlx.DB, userRepo *UserRepo.UserRepo, cache *cache.Client) *SessionRepo {
	return &SessionRepo{db: db, cache: cache}
}
