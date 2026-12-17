package pushdevice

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

func (r *PushDeviceRepo) GetByUserIDs(userIDs []int) ([]*domain.PushDevice, error) {
	if len(userIDs) == 0 {
		return []*domain.PushDevice{}, nil
	}

	sorted := append([]int(nil), userIDs...)
	sort.Ints(sorted)
	unique := make([]int, 0, len(sorted))
	for _, id := range sorted {
		if len(unique) == 0 || unique[len(unique)-1] != id {
			unique = append(unique, id)
		}
	}
	parts := make([]string, len(unique))
	for i, id := range unique {
		parts[i] = strconv.Itoa(id)
	}
	name := "users:" + strings.Join(parts, ",")

	devices, err := cache.Remember(nil, r.cache, "push", "", name, cache.DefaultTTL, func() (*[]*domain.PushDevice, error) {
		devices := make([]*domain.PushDevice, 0)

		query := `
		SELECT id, user_id, token, platform, environment, session_id, created_at, updated_at
		FROM push_devices
		WHERE user_id = ANY($1)
	`

		start := time.Now()
		err := r.db.Select(&devices, query, pq.Array(userIDs))
		metrics.ObserveDB("push_device_get_by_user_ids", time.Since(start), err)
		if err != nil {
			return nil, err
		}
		return &devices, nil
	})
	if err != nil {
		return nil, err
	}
	return *devices, nil
}
