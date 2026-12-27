package session

import (
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *SessionRepo) CreateWithAuthLookupID(session *domain.Session, authLookupID string) (*domain.Session, error) {
	query := `INSERT INTO sessions (token, user_id)
	          SELECT $1, id FROM users WHERE id = $2 AND auth_lookup_id = $3
	          FOR UPDATE
	          RETURNING id, token, user_id, revoked_at, created_at`

	var created domain.Session

	start := time.Now()

	err := r.db.QueryRow(query, session.Token, session.UserID, authLookupID).
		Scan(&created.ID, &created.Token, &created.UserID, &created.RevokedAt, &created.CreatedAt)

	duration := time.Since(start)

	metrics.ObserveDB("session_create_with_auth_lookup_id", duration, err)

	if err != nil {
		return nil, err
	}

	r.cache.Bump(nil, "session", "user:"+strconv.Itoa(session.UserID))
	r.cache.Bump(nil, "session", "list")
	return &created, nil
}
