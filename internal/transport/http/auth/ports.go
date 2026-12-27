package auth

import "github.com/ephmrl-team/bloom-backend/internal/domain"

type AuthApp interface {
	Register(req *domain.KeysRequest) (string, *domain.User, *domain.Session, error)
	LoginBegin(authLookupID string) (*domain.KeysRequest, string, string, error)
	LoginFinish(user_id, signature string) (string, *domain.User, *domain.Session, error)
	RecoveryKeyRotateBegin(userID int) (string, error)
	RecoveryKeyRotate(userID, currentSessionID int, req *domain.RecoveryKeyRotationRequest) ([]int, error)
}
