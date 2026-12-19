package user

import (
	"database/sql"
	"errors"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (u *UserApp) GetUserByUsername(username string) (*domain.User, error) {
	user, err := u.users.GetByUsername(username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.NotFound("user not found")
		}
		logger.LogError(err.Error(), "user-app")
		return nil, domain.Failed("failed to get user")
	}

	if user == nil {
		return nil, domain.NotFound("user not found")
	}

	if user.MlKemPublicKey == "" || user.EcdhPublicKey == "" || user.EdPublicKey == "" {
		return nil, domain.NotFound("user not found")
	}

	return user, nil
}
