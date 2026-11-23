package user

import (
	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (u *UserApp) SearchUsersByUsername(username string, limit, offset int) ([]*domain.User, error) {
	users, err := u.users.SearchUsersByUsername(username, limit, offset)
	if err != nil {
		logger.LogError(err.Error(), "user-app")
		return nil, domain.Failed("failed to search users")
	}

	if len(users) == 0 {
		return nil, domain.NotFound("users not found")
	}

	return users, nil
}
