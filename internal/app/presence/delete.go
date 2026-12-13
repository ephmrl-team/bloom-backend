package presence

import "context"

func (a *PresenceApp) Delete(userID int) error {
	return a.rdb.Del(context.Background(), lastSeenKey(userID)).Err()
}
