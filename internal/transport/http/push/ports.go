package push

import (
	"context"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

type PushApp interface {
	Register(ctx context.Context, userID int, sessionID int, req *domain.RegisterPushTokenRequest) error
	Unregister(ctx context.Context, userID int, token string) error
}
