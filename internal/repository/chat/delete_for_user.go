package chat

import (
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *ChatRepo) DeleteForUser(chatID, userID int) (*domain.ChatDeletion, []domain.MediaUploadRef, error) {
	start := time.Now()

	tx, err := r.db.Beginx()
	if err != nil {
		metrics.ObserveDB("chat_delete_for_user", time.Since(start), err)
		return nil, nil, err
	}
	defer tx.Rollback()

	var deletion domain.ChatDeletion

	err = tx.Get(&deletion, `
		INSERT INTO chat_deletions (chat_id, user_id, last_message_id, deleted_at)
		VALUES (
			$1,
			$2,
			COALESCE((SELECT MAX(id) FROM messages WHERE chat_id = $1), 0),
			now()
		)
		ON CONFLICT (chat_id, user_id) DO UPDATE SET
			last_message_id = GREATEST(chat_deletions.last_message_id, EXCLUDED.last_message_id),
			deleted_at = EXCLUDED.deleted_at
		RETURNING chat_id, user_id, last_message_id, deleted_at
	`, chatID, userID)
	if err != nil {
		metrics.ObserveDB("chat_delete_for_user", time.Since(start), err)
		return nil, nil, err
	}

	messageIDs := []int{}
	if err := tx.Select(&messageIDs, `SELECT id FROM messages WHERE chat_id = $1`, chatID); err != nil {
		metrics.ObserveDB("chat_delete_for_user", time.Since(start), err)
		return nil, nil, err
	}

	var uploadRefs []domain.MediaUploadRef
	if err := tx.Select(&uploadRefs, `
		DELETE FROM chat_local_wallpapers
		WHERE chat_id = $1 AND user_id = $2
		RETURNING upload_id, uploader_id AS user_id
	`, chatID, userID); err != nil {
		metrics.ObserveDB("chat_delete_for_user", time.Since(start), err)
		return nil, nil, err
	}

	if _, err := tx.Exec(`
		DELETE FROM chat_read_state
		WHERE chat_id = $1 AND user_id = $2
	`, chatID, userID); err != nil {
		metrics.ObserveDB("chat_delete_for_user", time.Since(start), err)
		return nil, nil, err
	}

	if _, err := tx.Exec(`
		DELETE FROM chat_mute_state
		WHERE chat_id = $1 AND user_id = $2
	`, chatID, userID); err != nil {
		metrics.ObserveDB("chat_delete_for_user", time.Since(start), err)
		return nil, nil, err
	}

	if _, err := tx.Exec(`
		DELETE FROM chat_pin_state
		WHERE chat_id = $1 AND user_id = $2
	`, chatID, userID); err != nil {
		metrics.ObserveDB("chat_delete_for_user", time.Since(start), err)
		return nil, nil, err
	}

	err = tx.Commit()
	metrics.ObserveDB("chat_delete_for_user", time.Since(start), err)
	if err != nil {
		return nil, nil, err
	}

	deletion.ForEveryone = false

	r.cache.Bump(nil, "chatdata", "chat:"+strconv.Itoa(chatID))

	messageScopes := make([]string, 0, len(messageIDs))
	for _, messageID := range messageIDs {
		messageScopes = append(messageScopes, "id:"+strconv.Itoa(messageID))
	}
	r.cache.BumpMany(nil, "message", messageScopes)

	r.cache.BumpMany(nil, "mute", []string{
		"user:" + strconv.Itoa(userID),
		"chat:" + strconv.Itoa(chatID),
	})
	r.cache.Bump(nil, "pin", "user:"+strconv.Itoa(userID))

	return &deletion, uploadRefs, nil
}
