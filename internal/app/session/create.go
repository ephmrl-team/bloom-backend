package session

import (
	"database/sql"
	"errors"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/crypto"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (s *SessionApp) CreateSession(user_id int) (string, *domain.Session, error) {
	user, err := s.users.GetByID(user_id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil, domain.NotFound("user not found")
		}
		logger.LogError(err.Error(), "session-app")
		return "", nil, domain.Failed("failed to get user")
	}
	if user == nil {
		return "", nil, domain.NotFound("user not found")
	}

	token, err := s.jwtSvc.GenerateToken(user.ID)
	if err != nil {
		logger.LogError(err.Error(), "session-app")
		return "", nil, domain.Failed("failed to generate token")
	}

	session, err := s.session.Create(&domain.Session{
		Token:  crypto.HashSHA256(token),
		UserID: user.ID,
	})
	if err != nil {
		logger.LogError(err.Error(), "session-app")
		return "", nil, domain.Failed("failed to create session")
	}

	return token, session, nil
}
