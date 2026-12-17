package message

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *MessageRepo) MarkChatRead(chatID, userID, lastReadMessageID int, readAt time.Time) (*domain.ChatReadState, error) {
	if lastReadMessageID <= 0 {
		return nil, nil
	}

	query := `
		INSERT INTO chat_read_state (chat_id, user_id, last_read_message_id, last_read_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (chat_id, user_id) DO UPDATE SET
			last_read_message_id = GREATEST(
				COALESCE(chat_read_state.last_read_message_id, 0),
				EXCLUDED.last_read_message_id
			),
			last_read_at = CASE
				WHEN EXCLUDED.last_read_message_id >= COALESCE(chat_read_state.last_read_message_id, 0)
				THEN EXCLUDED.last_read_at
				ELSE chat_read_state.last_read_at
			END
		RETURNING chat_id, user_id, last_read_message_id, last_read_at
	`

	var state domain.ChatReadState

	start := time.Now()
	err := r.db.Get(&state, query, chatID, userID, lastReadMessageID, readAt)
	duration := time.Since(start)

	metrics.ObserveDB("chat_read_state_mark", duration, err)

	if err != nil {
		return nil, err
	}

	r.bumpChatData(chatID)
	return &state, nil
}
