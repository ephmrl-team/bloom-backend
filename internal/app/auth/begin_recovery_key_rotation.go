package auth

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/generator"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (a *AuthApp) RecoveryKeyRotateBegin(userID int) (string, error) {
	user, err := a.users.GetByID(userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", domain.NotFound("user is not found")
		}
		logger.LogError(err.Error(), "auth-app")
		return "", domain.Failed("failed to get user")
	}
	if user == nil {
		return "", domain.NotFound("user is not found")
	}
	if user.BannedAt != nil {
		return "", domain.Forbidden("account is banned")
	}

	challenge, err := generator.GenerateChallenge()
	if err != nil {
		logger.LogError(err.Error(), "auth-app")
		return "", domain.Failed("failed to generate challenge")
	}

	err = a.rdb.Set(context.Background(), "auth:recovery_rotate:"+user.PublicID, challenge, 2*time.Minute).Err()
	if err != nil {
		logger.LogError(err.Error(), "auth-app")
		return "", domain.Failed("failed to save challenge")
	}

	return challenge, nil
}
