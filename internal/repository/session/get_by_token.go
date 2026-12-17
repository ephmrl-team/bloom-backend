package session

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
)

func (r *SessionRepo) GetByToken(token string) (*domain.Session, error) {
	return cache.Remember(nil, r.cache, "session", "token:"+token, "session", cache.DefaultTTL, func() (*domain.Session, error) {
		var session domain.Session

		query := `
	SELECT s.id, s.token, s.user_id, s.revoked_at, s.created_at, u.public_id AS user_public_id
	FROM sessions s
	JOIN users u ON u.id = s.user_id
	WHERE s.token = $1
	`

		start := time.Now()
		err := r.db.Get(&session, query, token)
		metrics.ObserveDB("session_get_by_token", time.Since(start), err)

		if err != nil {
			return nil, err
		}

		return &session, nil
	})
}
