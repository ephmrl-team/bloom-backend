package push

import (
	"context"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (p *PushApp) Unregister(ctx context.Context, userID int, token string) error {
	if token == "" {
		return domain.InvalidRequest("invalid push token")
	}

	if err := p.devices.DeleteByTokenAndUserID(token, userID); err != nil {
		logger.LogError(err.Error(), "push-app")
		return domain.Failed("failed to unregister push token")
	}

	return nil
}
