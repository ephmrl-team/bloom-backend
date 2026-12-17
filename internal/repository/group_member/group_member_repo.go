package groupmember

import (
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
	"github.com/jmoiron/sqlx"
)

type GroupMemberRepo struct {
	db    *sqlx.DB
	cache *cache.Client
}

func NewGroupMemberRepo(db *sqlx.DB, cache *cache.Client) *GroupMemberRepo {
	return &GroupMemberRepo{db: db, cache: cache}
}
