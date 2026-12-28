package session

import (
	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/crypto"
)

func (s *SessionApp) Authenticate(token string) (*domain.Session, *domain.User, error) {
	userID, err := s.tokenSvc.ExtractUserID(token)
	if err != nil {
		return nil, nil, domain.Unauthorized("failed to extract token")
	}

	user, err := s.users.GetByID(userID)
	if err != nil {
		return nil, nil, domain.Unauthorized("user not found")
	}
	if user.BannedAt != nil {
		return nil, nil, domain.Unauthorized("account is banned")
	}

	session, err := s.session.GetByToken(crypto.HashSHA256(token))
	if err != nil {
		return nil, nil, domain.Unauthorized("session not found")
	}

	if session.UserID != userID {
		return nil, nil, domain.Unauthorized("session not found")
	}

	return session, user, nil
}

func (s *SessionApp) GetSession(token string) (*domain.Session, error) {
	session, _, err := s.Authenticate(token)
	return session, err
}
