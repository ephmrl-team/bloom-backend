package chatmute

import (
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *ChatMuteRepo) Upsert(chatID, userID int) (*domain.ChatMuteState, error) {
	query := `
		INSERT INTO chat_mute_state (chat_id, user_id)
		VALUES ($1, $2)
		ON CONFLICT (chat_id, user_id) DO UPDATE SET
			chat_id = EXCLUDED.chat_id
		RETURNING chat_id, user_id, created_at
	`

	var state domain.ChatMuteState

	start := time.Now()
	err := r.db.Get(&state, query, chatID, userID)
	duration := time.Since(start)

	metrics.ObserveDB("chat_mute_state_upsert", duration, err)

	if err != nil {
		return nil, err
	}

	r.cache.BumpMany(nil, "mute", []string{"user:" + strconv.Itoa(userID), "chat:" + strconv.Itoa(chatID)})
	return &state, nil
}
