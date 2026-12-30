package chat

import (
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *ChatRepo) Delete(id int) ([]domain.MediaUploadRef, error) {
	start := time.Now()

	tx, err := r.db.Beginx()
	if err != nil {
		metrics.ObserveDB("chat_delete", time.Since(start), err)
		return nil, err
	}
	defer tx.Rollback()

	messageIDs := []int{}
	if err := tx.Select(&messageIDs, `SELECT id FROM messages WHERE chat_id = $1`, id); err != nil {
		metrics.ObserveDB("chat_delete", time.Since(start), err)
		return nil, err
	}

	muteUserIDs := []int{}
	if err := tx.Select(&muteUserIDs, `SELECT user_id FROM chat_mute_state WHERE chat_id = $1`, id); err != nil {
		metrics.ObserveDB("chat_delete", time.Since(start), err)
		return nil, err
	}

	pinUserIDs := []int{}
	if err := tx.Select(&pinUserIDs, `SELECT user_id FROM chat_pin_state WHERE chat_id = $1`, id); err != nil {
		metrics.ObserveDB("chat_delete", time.Since(start), err)
		return nil, err
	}

	var uploadRefs []domain.MediaUploadRef
	if err := tx.Select(&uploadRefs, `
		SELECT upload_id, user_id
		FROM (
			SELECT upload_id, uploader_id AS user_id FROM chat_wallpapers WHERE chat_id = $1
			UNION ALL
			SELECT upload_id, uploader_id AS user_id FROM chat_local_wallpapers WHERE chat_id = $1
		) refs
	`, id); err != nil {
		metrics.ObserveDB("chat_delete", time.Since(start), err)
		return nil, err
	}

	if _, err = tx.Exec(`DELETE FROM chat_wallpapers WHERE chat_id = $1`, id); err != nil {
		metrics.ObserveDB("chat_delete", time.Since(start), err)
		return nil, err
	}

	if _, err = tx.Exec(`DELETE FROM chat_local_wallpapers WHERE chat_id = $1`, id); err != nil {
		metrics.ObserveDB("chat_delete", time.Since(start), err)
		return nil, err
	}

	if _, err = tx.Exec(`DELETE FROM chat_read_state WHERE chat_id = $1`, id); err != nil {
		metrics.ObserveDB("chat_delete", time.Since(start), err)
		return nil, err
	}

	if _, err = tx.Exec(`DELETE FROM messages WHERE chat_id = $1 AND thread_root_id IS NOT NULL`, id); err != nil {
		metrics.ObserveDB("chat_delete", time.Since(start), err)
		return nil, err
	}

	if _, err = tx.Exec(`DELETE FROM messages WHERE chat_id = $1`, id); err != nil {
		metrics.ObserveDB("chat_delete", time.Since(start), err)
		return nil, err
	}

	if _, err = tx.Exec(`DELETE FROM chats WHERE id = $1`, id); err != nil {
		metrics.ObserveDB("chat_delete", time.Since(start), err)
		return nil, err
	}

	err = tx.Commit()
	metrics.ObserveDB("chat_delete", time.Since(start), err)
	if err != nil {
		return nil, err
	}

	chatScope := "id:" + strconv.Itoa(id)
	chatDataScope := "chat:" + strconv.Itoa(id)

	r.cache.Bump(nil, "chat", chatScope)
	r.cache.Bump(nil, "chatdata", chatDataScope)

	messageScopes := make([]string, 0, len(messageIDs))
	for _, messageID := range messageIDs {
		messageScopes = append(messageScopes, "id:"+strconv.Itoa(messageID))
	}
	r.cache.BumpMany(nil, "message", messageScopes)

	muteScopes := make([]string, 0, len(muteUserIDs)+1)
	muteScopes = append(muteScopes, chatDataScope)
	for _, userID := range muteUserIDs {
		muteScopes = append(muteScopes, "user:"+strconv.Itoa(userID))
	}
	r.cache.BumpMany(nil, "mute", muteScopes)

	pinScopes := make([]string, 0, len(pinUserIDs))
	for _, userID := range pinUserIDs {
		pinScopes = append(pinScopes, "user:"+strconv.Itoa(userID))
	}
	r.cache.BumpMany(nil, "pin", pinScopes)

	return uploadRefs, nil
}
