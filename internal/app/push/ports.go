package push

import (
	"context"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

type PushDeviceRepo interface {
	Upsert(device *domain.PushDevice) error
	DeleteByTokenAndUserID(token string, userID int) error
	DeleteByToken(token string) error
	DeleteByTokens(tokens []string) error
	GetByUserIDs(userIDs []int) ([]*domain.PushDevice, error)
}

type Sender interface {
	Send(ctx context.Context, device *domain.PushDevice, payload []byte, collapseID string) error
	IsUnregistered(err error) bool
}
