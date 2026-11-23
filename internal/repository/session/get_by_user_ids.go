package session

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/lib/pq"
)

func (r *SessionRepo) GetByUserIDs(ids []int) ([]*domain.Session, error) {
	sessions := make([]*domain.Session, 0)

	query := `
	SELECT s.id, s.token, s.user_id, s.revoked_at, s.created_at, u.public_id
	FROM sessions s
	JOIN users u ON u.id = s.user_id
	WHERE s.user_id = ANY($1)
	`

	start := time.Now()

	err := r.db.Select(&sessions, query, pq.Array(ids))

	duration := time.Since(start)

	metrics.ObserveDB("sessions_get_by_user_ids", duration, err)

	if err != nil {
		return nil, err
	}

	return sessions, nil
}
