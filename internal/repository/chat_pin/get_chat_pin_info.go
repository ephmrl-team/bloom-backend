package chatpin

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *ChatPinRepo) GetChatPinInfo(chatID, userID int) (*domain.ChatPinInfo, error) {
	query := `
		SELECT (s.chat_id IS NOT NULL) AS is_pinned
		FROM (VALUES ($1::int, $2::int)) AS p(chat_id, user_id)
		LEFT JOIN chat_pin_state s
			ON s.chat_id = p.chat_id AND s.user_id = p.user_id
	`

	var isPinned bool

	start := time.Now()
	err := r.db.QueryRow(query, chatID, userID).Scan(&isPinned)
	duration := time.Since(start)

	metrics.ObserveDB("chat_pin_state_get_info", duration, err)

	if err != nil {
		return nil, err
	}

	return &domain.ChatPinInfo{
		IsPinned: isPinned,
	}, nil
}
