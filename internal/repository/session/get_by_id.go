package session

import (
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
)

func (r *SessionRepo) GetByID(id int) (*domain.Session, error) {
	return cache.Remember(nil, r.cache, "session", "id:"+strconv.Itoa(id), "session", cache.DefaultTTL, func() (*domain.Session, error) {
		var session domain.Session

		query := `
	SELECT s.id, s.token, s.user_id, s.revoked_at, s.created_at, u.public_id AS user_public_id
	FROM sessions s
	JOIN users u ON u.id = s.user_id
	WHERE s.id = $1
	`

		start := time.Now()
		err := r.db.Get(&session, query, id)
		metrics.ObserveDB("session_get_by_id", time.Since(start), err)

		if err != nil {
			return nil, err
		}

		return &session, nil
	})
}
