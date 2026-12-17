package chatmute

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/lib/pq"
)

func (r *ChatMuteRepo) GetMutedChatIDs(userID int, chatIDs []int) (map[int]bool, error) {
	result := make(map[int]bool, len(chatIDs))
	if len(chatIDs) == 0 {
		return result, nil
	}

	query := `
		SELECT chat_id
		FROM chat_mute_state
		WHERE user_id = $1
			AND chat_id = ANY($2)
	`

	ids := make([]int, 0, len(chatIDs))
	start := time.Now()
	err := r.db.Select(&ids, query, userID, pq.Array(chatIDs))
	metrics.ObserveDB("chat_mute_state_get_muted_chat_ids", time.Since(start), err)
	if err != nil {
		return nil, err
	}

	for _, id := range ids {
		result[id] = true
	}

	return result, nil
}
