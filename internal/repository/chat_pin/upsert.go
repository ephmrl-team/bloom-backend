package chatpin

import (
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *ChatPinRepo) Upsert(chatID, userID int) (*domain.ChatPinState, error) {
	query := `
		INSERT INTO chat_pin_state (chat_id, user_id)
		VALUES ($1, $2)
		ON CONFLICT (chat_id, user_id) DO UPDATE SET
			chat_id = EXCLUDED.chat_id
		RETURNING chat_id, user_id, created_at
	`

	var state domain.ChatPinState

	start := time.Now()
	err := r.db.Get(&state, query, chatID, userID)
	duration := time.Since(start)

	metrics.ObserveDB("chat_pin_state_upsert", duration, err)

	if err != nil {
		return nil, err
	}

	r.cache.Bump(nil, "pin", "user:"+strconv.Itoa(userID))
	return &state, nil
}
