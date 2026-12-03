package presence

import (
	"context"
	"time"
)

func (p *PresenceApp) Touch(userID int) error {
	ctx := context.Background()

	return p.rdb.Set(ctx, lastSeenKey(userID), time.Now().UnixMilli(), 0).Err()
}
