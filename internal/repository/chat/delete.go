package chat

import (
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *ChatRepo) Delete(id int) error {
	query := `DELETE FROM chats WHERE id = $1`

	start := time.Now()

	_, err := r.db.Exec(query, id)

	metrics.ObserveDB("chat_delete", time.Since(start), err)
	if err == nil {
		r.cache.Bump(nil, "chat", "")
		r.cache.Bump(nil, "group", "")
		r.cache.Bump(nil, "message", "")
		r.cache.Bump(nil, "mute", "")
		r.cache.Bump(nil, "pin", "")
		r.cache.Bump(nil, "chatdata", "chat:"+strconv.Itoa(id))
	}

	return err
}
