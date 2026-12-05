package push

import (
	"context"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (p *PushApp) Register(ctx context.Context, userID int, sessionID int, req *domain.RegisterPushTokenRequest) error {
	if req.Token == "" {
		return domain.InvalidRequest("invalid push token")
	}

	platform := req.Platform
	if platform == "" {
		platform = "ios"
	}

	environment := req.Environment
	if environment == "" {
		environment = "sandbox"
	}

	if environment != "sandbox" && environment != "production" {
		return domain.InvalidRequest("invalid push environment")
	}

	device := &domain.PushDevice{
		UserID:      userID,
		Token:       req.Token,
		Platform:    platform,
		Environment: environment,
		SessionID:   &sessionID,
	}

	if err := p.devices.Upsert(device); err != nil {
		logger.LogError(err.Error(), "push-app")
		return domain.Failed("failed to register push token")
	}

	return nil
}
