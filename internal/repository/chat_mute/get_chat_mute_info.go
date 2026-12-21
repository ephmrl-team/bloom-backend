package chatmute

import (
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
)

func (r *ChatMuteRepo) GetChatMuteInfo(chatID, userID int) (*domain.ChatMuteInfo, error) {
	name := "info:" + strconv.Itoa(chatID) + ":" + strconv.Itoa(userID)
	return cache.Remember(nil, r.cache, "mute", "user:"+strconv.Itoa(userID), name, cache.DefaultTTL, func() (*domain.ChatMuteInfo, error) {
		query := `
		SELECT (s.chat_id IS NOT NULL) AS is_muted
		FROM (VALUES ($1::int, $2::int)) AS p(chat_id, user_id)
		LEFT JOIN chat_mute_state s
			ON s.chat_id = p.chat_id AND s.user_id = p.user_id
	`

		var isMuted bool

		start := time.Now()
		err := r.db.QueryRow(query, chatID, userID).Scan(&isMuted)
		metrics.ObserveDB("chat_mute_state_get_info", time.Since(start), err)

		if err != nil {
			return nil, err
		}

		return &domain.ChatMuteInfo{IsMuted: isMuted}, nil
	})
}
