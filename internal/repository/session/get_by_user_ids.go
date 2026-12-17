package session

import (
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
	"github.com/lib/pq"
)

func (r *SessionRepo) GetByUserIDs(ids []int) ([]*domain.Session, error) {
	sorted := append([]int(nil), ids...)
	sort.Ints(sorted)
	parts := make([]string, len(sorted))
	for i, id := range sorted {
		parts[i] = strconv.Itoa(id)
	}
	name := "users:" + strings.Join(parts, ",")

	sessions, err := cache.Remember(nil, r.cache, "session", "list", name, cache.DefaultTTL, func() (*[]*domain.Session, error) {
		sessions := make([]*domain.Session, 0)

		query := `
	SELECT s.id, s.token, s.user_id, s.revoked_at, s.created_at, u.public_id AS user_public_id
	FROM sessions s
	JOIN users u ON u.id = s.user_id
	WHERE s.user_id = ANY($1)
	`

		start := time.Now()
		err := r.db.Select(&sessions, query, pq.Array(ids))
		metrics.ObserveDB("sessions_get_by_user_ids", time.Since(start), err)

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
