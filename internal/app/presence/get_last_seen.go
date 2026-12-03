package presence

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
	"github.com/redis/go-redis/v9"
)

func (p *PresenceApp) GetLastSeen(userID int) (*time.Time, error) {
	ctx := context.Background()

	value, err := p.rdb.Get(ctx, lastSeenKey(userID)).Int64()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		logger.LogError(err.Error(), "presence-app")
		return nil, domain.Failed("failed to get last seen")
	}

	lastSeen := time.UnixMilli(value)

	return &lastSeen, nil
}
