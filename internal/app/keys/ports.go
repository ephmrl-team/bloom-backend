package keys

import (
	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

type KeysRepo interface {
	GetByUserID(user_id int, keys_type string) (*domain.EncryptedKeys, error)
	Create(keys *domain.EncryptedKeys) (*domain.EncryptedKeys, error)
	Delete(user_id int) error
}

type UserRepo interface {
	GetByID(id int) (*domain.User, error)
	UpdatePublicKeys(userID int, kyber, ecdh, ed string) error
}
