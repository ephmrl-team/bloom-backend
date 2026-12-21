package chatmute

import (
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *ChatMuteRepo) Delete(chatID, userID int) error {
	query := `DELETE FROM chat_mute_state WHERE chat_id = $1 AND user_id = $2`

	start := time.Now()
	_, err := r.db.Exec(query, chatID, userID)
	metrics.ObserveDB("chat_mute_state_delete", time.Since(start), err)
	if err == nil {
		r.cache.BumpMany(nil, "mute", []string{"user:" + strconv.Itoa(userID), "chat:" + strconv.Itoa(chatID)})
	}
	return err
}
