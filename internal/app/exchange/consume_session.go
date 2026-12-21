package exchange

import (
	"context"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
	"github.com/redis/go-redis/v9"
)

var consumeSessionScript = redis.NewScript(`
local value = redis.call("GET", KEYS[1])
if not value then
    return -1
end
local remaining = redis.call("DECR", KEYS[1])
if remaining <= 0 then
    redis.call("DEL", KEYS[1])
end
return remaining
`)

func (e *ExchangeApp) ConsumeSession(roomID string) (bool, error) {
	remaining, err := consumeSessionScript.Run(context.Background(), e.rdb, []string{sessionKeyPrefix + roomID}).Int()
	if err != nil {
		logger.LogError(err.Error(), "exchange-app")
		return false, domain.Failed("failed to validate room")
	}

	return remaining >= 0, nil
}
