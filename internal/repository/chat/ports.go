package chat

import "github.com/ephmrl-team/bloom-backend/internal/domain"

type UserRepo interface {
	GetUsersByIDs(ids []int) ([]domain.User, error)
}
