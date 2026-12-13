package userblock

import "github.com/jmoiron/sqlx"

type UserBlockRepo struct {
	db *sqlx.DB
}

func NewUserBlockRepo(db *sqlx.DB) *UserBlockRepo {
	return &UserBlockRepo{db: db}
}
