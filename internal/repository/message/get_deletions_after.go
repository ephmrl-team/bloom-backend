package message

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *MessageRepo) GetDeletionsAfter(chatID, userID, afterID, count int) ([]*domain.MessageDeletion, error) {
	start := time.Now()

	rows, err := r.db.Query(`
		SELECT id, chat_id, message_id, user_id, user_id = 0 AS for_everyone, deleted_at
		FROM message_deletions
		WHERE chat_id = $1
			AND id > $2
			AND (user_id = 0 OR user_id = $3)
		ORDER BY id ASC
		LIMIT $4
	`, chatID, afterID, userID, count)

	metrics.ObserveDB("messages_get_deletions_after", time.Since(start), err)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	deletions := make([]*domain.MessageDeletion, 0)
	for rows.Next() {
		var deletion domain.MessageDeletion
		if err := rows.Scan(
			&deletion.ID,
			&deletion.ChatID,
			&deletion.MessageID,
			&deletion.UserID,
			&deletion.ForEveryone,
			&deletion.DeletedAt,
		); err != nil {
			return nil, err
		}
		deletions = append(deletions, &deletion)
	}

	return deletions, rows.Err()
}
