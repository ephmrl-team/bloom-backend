package pushdevice

import (
	"github.com/jmoiron/sqlx"
)

type PushDeviceRepo struct {
	db *sqlx.DB
}

func NewPushDeviceRepo(db *sqlx.DB) *PushDeviceRepo {
	return &PushDeviceRepo{db: db}
}
