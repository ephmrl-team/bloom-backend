package groupmember

import "github.com/ephmrl-team/bloom-backend/internal/domain"

type UserRepo interface {
	GetByID(id int) (*domain.User, error)
}
