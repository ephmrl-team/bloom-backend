package presence

import (
	"context"
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (p *PresenceApp) GetLastSeenMany(userIDs []int) (map[int]*time.Time, error) {
	lastSeen := make(map[int]*time.Time, len(userIDs))

	if len(userIDs) == 0 {
		return lastSeen, nil
	}

	keys := make([]string, len(userIDs))
	for i := range userIDs {
		keys[i] = lastSeenKey(userIDs[i])
	}

	ctx := context.Background()

	values, err := p.rdb.MGet(ctx, keys...).Result()
	if err != nil {
		logger.LogError(err.Error(), "presence-app")
		return nil, domain.Failed("failed to get last seen")
	}

	for i := range values {
		value, ok := values[i].(string)
		if !ok {
			continue
		}

		milliseconds, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			continue
		}

		lastSeenAt := time.UnixMilli(milliseconds)
		lastSeen[userIDs[i]] = &lastSeenAt
	}

	return lastSeen, nil
}
