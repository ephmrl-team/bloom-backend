package pushdevice

import (
	"sort"
	"strconv"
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

	scopes := make([]string, len(unique))
	for i, id := range unique {
		scopes[i] = "user:" + strconv.Itoa(id)
	}

	versions, err := r.cache.Versions(nil, "push", scopes)
	if err != nil {
		return r.getDevicesByUserIDsFromDB(unique)
	}

	keys := make([]string, len(unique))
	for i, scope := range scopes {
		keys[i] = r.cache.Key("push", scope, "devices", versions[scope])
	}

	raw, hits, err := r.cache.GetMany(nil, keys)
	if err != nil {
		return r.getDevicesByUserIDsFromDB(unique)
	}

	devices := make([]*domain.PushDevice, 0)
	missing := make([]int, 0)
	for i, id := range unique {
		if hits[i] {
			if cached, err := cache.Decode[[]*domain.PushDevice](raw[i]); err == nil {
				devices = append(devices, cached...)
				continue
			}
		}
		missing = append(missing, id)
	}

	if len(missing) == 0 {
		return devices, nil
	}

	fetched, err := r.getDevicesByUserIDsFromDB(missing)
	if err != nil {
		return nil, err
	}
	devices = append(devices, fetched...)

	byUser := make(map[int][]*domain.PushDevice, len(missing))
	for _, device := range fetched {
		byUser[device.UserID] = append(byUser[device.UserID], device)
	}

	items := make(map[string]any, len(missing))
	for _, id := range missing {
		scope := "user:" + strconv.Itoa(id)
		list := byUser[id]
		if list == nil {
			list = []*domain.PushDevice{}
		}
		items[r.cache.Key("push", scope, "devices", versions[scope])] = list
	}
	if err := r.cache.SetMany(nil, items, cache.DefaultTTL); err != nil {
		metrics.ObserveCache("push_device_get_by_user_ids_set", err)
	}

	return devices, nil
}

func (r *PushDeviceRepo) getDevicesByUserIDsFromDB(userIDs []int) ([]*domain.PushDevice, error) {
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
	return devices, nil
}
