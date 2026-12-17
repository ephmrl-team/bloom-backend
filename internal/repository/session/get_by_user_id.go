package session

import (
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
)

func (r *SessionRepo) GetByUserID(id int) ([]*domain.Session, error) {
	sessions, err := cache.Remember(nil, r.cache, "session", "user:"+strconv.Itoa(id), "sessions", cache.DefaultTTL, func() (*[]*domain.Session, error) {
		sessions := make([]*domain.Session, 0)

		query := `
	SELECT s.id, s.token, s.user_id, s.revoked_at, s.created_at, u.public_id AS user_public_id
	FROM sessions s
	JOIN users u ON u.id = s.user_id
	WHERE s.user_id = $1
	`

		start := time.Now()
		err := r.db.Select(&sessions, query, id)
		metrics.ObserveDB("sessions_get_by_user_id", time.Since(start), err)

		if err != nil {
			return nil, err
		}

		return &sessions, nil
	})
	if err != nil {
		return nil, err
	}
	return *sessions, nil
}
