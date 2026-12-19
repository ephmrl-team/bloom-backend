package chat

import (
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *ChatRepo) Delete(id int) error {
	start := time.Now()

	tx, err := r.db.Beginx()
	if err != nil {
		metrics.ObserveDB("chat_delete", time.Since(start), err)
		return err
	}
	defer tx.Rollback()

	if _, err = tx.Exec(`DELETE FROM chat_read_state WHERE chat_id = $1`, id); err != nil {
		metrics.ObserveDB("chat_delete", time.Since(start), err)
		return err
	}

	if _, err = tx.Exec(`DELETE FROM messages WHERE chat_id = $1 AND thread_root_id IS NOT NULL`, id); err != nil {
		metrics.ObserveDB("chat_delete", time.Since(start), err)
		return err
	}

	if _, err = tx.Exec(`DELETE FROM messages WHERE chat_id = $1`, id); err != nil {
		metrics.ObserveDB("chat_delete", time.Since(start), err)
		return err
	}

	if _, err = tx.Exec(`DELETE FROM chats WHERE id = $1`, id); err != nil {
		metrics.ObserveDB("chat_delete", time.Since(start), err)
		return err
	}

	err = tx.Commit()
	metrics.ObserveDB("chat_delete", time.Since(start), err)
	if err != nil {
		return err
	}

	r.cache.Bump(nil, "chat", "")
	r.cache.Bump(nil, "group", "")
	r.cache.Bump(nil, "message", "")
	r.cache.Bump(nil, "mute", "")
	r.cache.Bump(nil, "pin", "")
	r.cache.Bump(nil, "chatdata", "chat:"+strconv.Itoa(id))

	return nil
}
