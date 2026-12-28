package chat

import (
	"encoding/json"
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
)

func (r *ChatRepo) GetMembership(id int) ([]domain.Member, error) {
	members, err := cache.Remember(nil, r.cache, "chat", "id:"+strconv.Itoa(id), "members", cache.DefaultTTL, func() (*[]domain.Member, error) {
		var membersJSON []byte

		start := time.Now()
		err := r.db.QueryRow(`SELECT members FROM chats WHERE id=$1`, id).Scan(&membersJSON)
		metrics.ObserveDB("chat_get_membership", time.Since(start), err)
		if err != nil {
			return nil, err
		}

		members := make([]domain.Member, 0)
		if len(membersJSON) > 0 {
			if err := json.Unmarshal(membersJSON, &members); err != nil {
				return nil, err
			}
		}
		return &members, nil
	})
	if err != nil {
		return nil, err
	}
	return *members, nil
}
