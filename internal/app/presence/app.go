package presence

import (
	"strconv"

	"github.com/redis/go-redis/v9"
)

type PresenceApp struct {
	rdb *redis.Client
}

func NewPresenceApp(rdb *redis.Client) *PresenceApp {
	return &PresenceApp{
		rdb: rdb,
	}
}

func lastSeenKey(userID int) string {
	return "presence:last_seen:" + strconv.Itoa(userID)
}
