package message

import (
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
)

func (r *MessageRepo) GetChatLastReadMessage(chatID, userID int) (*domain.Message, error) {
	return cache.Remember(nil, r.cache, "chatdata", chatDataScope(chatID), "last_read_message:"+strconv.Itoa(userID), cache.DefaultTTL, func() (*domain.Message, error) {
		var message domain.Message

		query := `SELECT
		m.id,
		m.version,
		m.ciphertext,
		m.nonce,
		m.salt,
		m.chat_id,
		m.reply_to,
		m.thread_root_id
	FROM chat_read_state s
	JOIN messages m ON m.id = s.last_read_message_id
	WHERE s.chat_id = $1 AND s.user_id = $2
		AND NOT EXISTS (
			SELECT 1 FROM message_deletions d
			WHERE d.message_id = m.id AND (d.user_id = 0 OR d.user_id = $2)
		)
		AND NOT EXISTS (
			SELECT 1 FROM chat_deletions cd
			WHERE cd.chat_id = m.chat_id AND cd.user_id = $2 AND m.id <= cd.last_message_id
		)`

		start := time.Now()

		err := r.db.Get(&message, query, chatID, userID)

		duration := time.Since(start)

		metrics.ObserveDB("message_get_chat_last_read", duration, err)

		if err != nil {
			return nil, err
		}

		return &message, nil
	})
}
