package session

import (
	"database/sql"
	"errors"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/crypto"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (s *SessionApp) CreateSessionForAuthLookupID(user_id int, authLookupID string) (string, *domain.Session, error) {
	token, err := s.jwtSvc.GenerateToken(user_id)
	if err != nil {
		logger.LogError(err.Error(), "session-app")
		return "", nil, domain.Failed("failed to generate token")
	}

	session, err := s.session.CreateWithAuthLookupID(&domain.Session{
		Token:  crypto.HashSHA256(token),
		UserID: user_id,
	}, authLookupID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil, domain.Expired("login challenge expired or already used")
		}
		logger.LogError(err.Error(), "session-app")
		return "", nil, domain.Failed("failed to create session")
	}

	return token, session, nil
}
