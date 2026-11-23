package session

import (
	UserRepo "github.com/ephmrl-team/bloom-backend/internal/repository/user"
	"github.com/jmoiron/sqlx"
)

type SessionRepo struct {
	db *sqlx.DB
}

func NewSessionRepo(db *sqlx.DB, userRepo *UserRepo.UserRepo) *SessionRepo {
	return &SessionRepo{db: db}
}
