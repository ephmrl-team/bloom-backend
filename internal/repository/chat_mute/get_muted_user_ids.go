package chatmute

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/lib/pq"
)

func (r *ChatMuteRepo) GetMutedUserIDs(chatID int, userIDs []int) ([]int, error) {
	mutedUserIDs := make([]int, 0)
	if len(userIDs) == 0 {
		return mutedUserIDs, nil
	}

	query := `
		SELECT user_id
		FROM chat_mute_state
		WHERE chat_id = $1
			AND user_id = ANY($2)
	`

	start := time.Now()
	err := r.db.Select(&mutedUserIDs, query, chatID, pq.Array(userIDs))
	metrics.ObserveDB("chat_mute_state_get_muted_user_ids", time.Since(start), err)
	return mutedUserIDs, err
}
