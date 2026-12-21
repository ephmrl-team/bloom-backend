package chatpin

import (
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *ChatPinRepo) Delete(chatID, userID int) error {
	query := `DELETE FROM chat_pin_state WHERE chat_id = $1 AND user_id = $2`

	start := time.Now()
	_, err := r.db.Exec(query, chatID, userID)
	metrics.ObserveDB("chat_pin_state_delete", time.Since(start), err)
	if err == nil {
		r.cache.Bump(nil, "pin", "user:"+strconv.Itoa(userID))
	}
	return err
}
