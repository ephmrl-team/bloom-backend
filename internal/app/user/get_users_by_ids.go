package user

import (
	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (u *UserApp) GetUsersByIDs(ids []int) ([]domain.User, error) {
	users, err := u.users.GetUsersByIDs(ids)
	if err != nil {
		logger.LogError(err.Error(), "user-app")
		return nil, domain.Failed("failed to get users")
	}

	if users == nil {
		users = []domain.User{}
	}

	return users, nil
}
