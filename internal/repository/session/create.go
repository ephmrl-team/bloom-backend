package session

import (
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *SessionRepo) Create(session *domain.Session) (*domain.Session, error) {
	query := `INSERT INTO sessions (token, user_id)
	          VALUES ($1, $2)
	          RETURNING id, token, user_id, revoked_at, created_at`

	var created domain.Session

	start := time.Now()

	err := r.db.QueryRow(query, session.Token, session.UserID).
		Scan(&created.ID, &created.Token, &created.UserID, &created.RevokedAt, &created.CreatedAt)

	duration := time.Since(start)

	metrics.ObserveDB("session_create", duration, err)

	if err != nil {
		return nil, err
	}

	r.cache.Bump(nil, "session", "user:"+strconv.Itoa(session.UserID))
	r.cache.Bump(nil, "session", "list")
	return &created, nil
}
