package user

import (
	"context"
	"strconv"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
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

func userIDScope(id int) string {
	return "id:" + strconv.Itoa(id)
}

func userPublicScope(publicID string) string {
	return "public:" + publicID
}

func userUsernameScope(username string) string {
	return "username:" + username
}

func userAuthScope(authLookupID string) string {
	return "auth:" + authLookupID
}

func (r *UserRepo) bumpUserScopes(ctx context.Context, scopes ...string) {
	r.cache.BumpMany(ctx, "user", scopes)
}

func (r *UserRepo) bumpUser(ctx context.Context, user *domain.User) {
	r.bumpUserScopes(ctx, userIDScope(user.ID), userPublicScope(user.PublicID), userUsernameScope(user.Username), userAuthScope(user.AuthLookupID))
}
