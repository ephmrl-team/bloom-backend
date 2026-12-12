package user

import "github.com/ephmrl-team/bloom-backend/internal/domain"

type UserApp interface {
	GetUserByID(id int) (*domain.User, error)
	GetUserByPublicID(id string) (*domain.User, error)
	SearchUsersByUsername(username string, limit, offset int) ([]*domain.User, error)
	EditUser(user_id int, editedUser *domain.User) (*domain.User, error)
}
