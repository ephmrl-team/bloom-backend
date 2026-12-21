package user

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/lib/pq"
)

func (r *UserRepo) DeleteAccount(ctx context.Context, userID int) ([]int, []int, error) {
	start := time.Now()
	deletedChatIDs := []int{}
	affectedPeerIDs := []int{}

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		metrics.ObserveDB("user_delete_account", time.Since(start), err)
		return nil, nil, err
	}
	defer tx.Rollback()

	var deletedUser domain.User
	err = tx.GetContext(ctx, &deletedUser, `SELECT id, public_id, auth_lookup_id, username FROM users WHERE id = $1`, userID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		metrics.ObserveDB("user_delete_account", time.Since(start), err)
		return nil, nil, err
	}

	rows, err := tx.QueryContext(ctx, `
		SELECT
			c.id,
			COALESCE((
				SELECT (m->>'id')::int
				FROM jsonb_array_elements(c.members) m
				WHERE (m->>'id')::int <> $1
				LIMIT 1
			), 0)
		FROM chats c
		WHERE c.type = 'private'
		  AND c.members @> jsonb_build_array(jsonb_build_object('id', $1::int))
	`, userID)
	if err != nil {
		metrics.ObserveDB("user_delete_account", time.Since(start), err)
		return nil, nil, err
	}
	for rows.Next() {
		var chatID, peerID int
		if err := rows.Scan(&chatID, &peerID); err != nil {
			rows.Close()
			metrics.ObserveDB("user_delete_account", time.Since(start), err)
			return nil, nil, err
		}
		deletedChatIDs = append(deletedChatIDs, chatID)
		affectedPeerIDs = append(affectedPeerIDs, peerID)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		metrics.ObserveDB("user_delete_account", time.Since(start), err)
		return nil, nil, err
	}
	rows.Close()

	readStateRows, err := tx.QueryContext(ctx, `SELECT DISTINCT chat_id FROM chat_read_state WHERE user_id = $1`, userID)
	if err != nil {
		metrics.ObserveDB("user_delete_account", time.Since(start), err)
		return nil, nil, err
	}
	userReadStateChatIDs := []int{}
	for readStateRows.Next() {
		var chatID int
		if err := readStateRows.Scan(&chatID); err != nil {
			readStateRows.Close()
			metrics.ObserveDB("user_delete_account", time.Since(start), err)
			return nil, nil, err
		}
		userReadStateChatIDs = append(userReadStateChatIDs, chatID)
	}
	if err := readStateRows.Err(); err != nil {
		readStateRows.Close()
		metrics.ObserveDB("user_delete_account", time.Since(start), err)
		return nil, nil, err
	}
	readStateRows.Close()

	memberChatIDs := []int{}
	if err := tx.SelectContext(ctx, &memberChatIDs, `SELECT DISTINCT chat_id FROM group_members WHERE member_id = $1`, userID); err != nil {
		metrics.ObserveDB("user_delete_account", time.Since(start), err)
		return nil, nil, err
	}

	creatorRows, err := tx.QueryContext(ctx, `
		SELECT chat_id FROM group_members
		WHERE member_id = $1 AND role = 'creator'
	`, userID)
	if err != nil {
		metrics.ObserveDB("user_delete_account", time.Since(start), err)
		return nil, nil, err
	}
	creatorChatIDs := []int{}
	for creatorRows.Next() {
		var chatID int
		if err := creatorRows.Scan(&chatID); err != nil {
			creatorRows.Close()
			metrics.ObserveDB("user_delete_account", time.Since(start), err)
			return nil, nil, err
		}
		creatorChatIDs = append(creatorChatIDs, chatID)
	}
	if err := creatorRows.Err(); err != nil {
		creatorRows.Close()
		metrics.ObserveDB("user_delete_account", time.Since(start), err)
		return nil, nil, err
	}
	creatorRows.Close()

	deletedGroupChatIDs := []int{}
	if len(creatorChatIDs) > 0 {
		if err := tx.SelectContext(ctx, &deletedGroupChatIDs, `
			SELECT c.id
			FROM chats c
			WHERE c.id = ANY($1)
			  AND NOT EXISTS (
				SELECT 1 FROM group_members gm
				WHERE gm.chat_id = c.id AND gm.member_id <> $2
			  )
		`, pq.Array(creatorChatIDs), userID); err != nil {
			metrics.ObserveDB("user_delete_account", time.Since(start), err)
			return nil, nil, err
		}
	}

	allDeletedChatIDs := make([]int, 0, len(deletedChatIDs)+len(deletedGroupChatIDs))
	seenDeletedChat := make(map[int]bool, cap(allDeletedChatIDs))
	for _, chatID := range append(append([]int{}, deletedChatIDs...), deletedGroupChatIDs...) {
		if seenDeletedChat[chatID] {
			continue
		}
		seenDeletedChat[chatID] = true
		allDeletedChatIDs = append(allDeletedChatIDs, chatID)
	}

	messageIDs := []int{}
	if len(allDeletedChatIDs) > 0 {
		if err := tx.SelectContext(ctx, &messageIDs, `SELECT id FROM messages WHERE chat_id = ANY($1)`, pq.Array(allDeletedChatIDs)); err != nil {
			metrics.ObserveDB("user_delete_account", time.Since(start), err)
			return nil, nil, err
		}
	}

	muteUserIDs := []int{}
	if len(deletedChatIDs) > 0 {
		if err := tx.SelectContext(ctx, &muteUserIDs, `SELECT DISTINCT user_id FROM chat_mute_state WHERE chat_id = ANY($1) OR user_id = $2`, pq.Array(deletedChatIDs), userID); err != nil {
			metrics.ObserveDB("user_delete_account", time.Since(start), err)
			return nil, nil, err
		}
	} else {
		if err := tx.SelectContext(ctx, &muteUserIDs, `SELECT DISTINCT user_id FROM chat_mute_state WHERE user_id = $1`, userID); err != nil {
			metrics.ObserveDB("user_delete_account", time.Since(start), err)
			return nil, nil, err
		}
	}

	userMutedChatIDs := []int{}
	if err := tx.SelectContext(ctx, &userMutedChatIDs, `SELECT chat_id FROM chat_mute_state WHERE user_id = $1`, userID); err != nil {
		metrics.ObserveDB("user_delete_account", time.Since(start), err)
		return nil, nil, err
	}

	pinUserIDs := []int{}
	if len(deletedChatIDs) > 0 {
		if err := tx.SelectContext(ctx, &pinUserIDs, `SELECT DISTINCT user_id FROM chat_pin_state WHERE chat_id = ANY($1) OR user_id = $2`, pq.Array(deletedChatIDs), userID); err != nil {
			metrics.ObserveDB("user_delete_account", time.Since(start), err)
			return nil, nil, err
		}
	} else {
		if err := tx.SelectContext(ctx, &pinUserIDs, `SELECT DISTINCT user_id FROM chat_pin_state WHERE user_id = $1`, userID); err != nil {
			metrics.ObserveDB("user_delete_account", time.Since(start), err)
			return nil, nil, err
		}
	}

	blockPeerIDs := []int{}
	if err := tx.SelectContext(ctx, &blockPeerIDs, `
		SELECT CASE WHEN blocker_id = $1 THEN blocked_id ELSE blocker_id END
		FROM user_blocks
		WHERE blocker_id = $1 OR blocked_id = $1
	`, userID); err != nil {
		metrics.ObserveDB("user_delete_account", time.Since(start), err)
		return nil, nil, err
	}

	if len(deletedChatIDs) > 0 {
		chatIDs := pq.Array(deletedChatIDs)
		if _, err := tx.ExecContext(ctx, `DELETE FROM messages WHERE chat_id = ANY($1)`, chatIDs); err != nil {
			metrics.ObserveDB("user_delete_account", time.Since(start), err)
			return nil, nil, err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM chat_read_state WHERE chat_id = ANY($1) OR user_id = $2`, chatIDs, userID); err != nil {
			metrics.ObserveDB("user_delete_account", time.Since(start), err)
			return nil, nil, err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM chat_mute_state WHERE chat_id = ANY($1) OR user_id = $2`, chatIDs, userID); err != nil {
			metrics.ObserveDB("user_delete_account", time.Since(start), err)
			return nil, nil, err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM chat_pin_state WHERE chat_id = ANY($1) OR user_id = $2`, chatIDs, userID); err != nil {
			metrics.ObserveDB("user_delete_account", time.Since(start), err)
			return nil, nil, err
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM chats WHERE id = ANY($1)`, chatIDs); err != nil {
			metrics.ObserveDB("user_delete_account", time.Since(start), err)
			return nil, nil, err
		}
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM group_encrypted_keys WHERE member_id = $1`, userID); err != nil {
		metrics.ObserveDB("user_delete_account", time.Since(start), err)
		return nil, nil, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM group_members WHERE member_id = $1`, userID); err != nil {
		metrics.ObserveDB("user_delete_account", time.Since(start), err)
		return nil, nil, err
	}

	if len(creatorChatIDs) > 0 {
		chatIDs := pq.Array(creatorChatIDs)

		if _, err := tx.ExecContext(ctx, `
			DELETE FROM messages
			WHERE chat_id = ANY($1)
			  AND NOT EXISTS (
				SELECT 1 FROM group_members gm WHERE gm.chat_id = messages.chat_id
			  )
		`, chatIDs); err != nil {
			metrics.ObserveDB("user_delete_account", time.Since(start), err)
			return nil, nil, err
		}

		if _, err := tx.ExecContext(ctx, `
			DELETE FROM group_encrypted_keys
			WHERE chat_id = ANY($1)
			  AND NOT EXISTS (
				SELECT 1 FROM group_members gm WHERE gm.chat_id = group_encrypted_keys.chat_id
			  )
		`, chatIDs); err != nil {
			metrics.ObserveDB("user_delete_account", time.Since(start), err)
			return nil, nil, err
		}

		if _, err := tx.ExecContext(ctx, `
			DELETE FROM chats c
			WHERE c.id = ANY($1)
			  AND NOT EXISTS (
				SELECT 1 FROM group_members gm WHERE gm.chat_id = c.id
			  )
		`, chatIDs); err != nil {
			metrics.ObserveDB("user_delete_account", time.Since(start), err)
			return nil, nil, err
		}

		if _, err := tx.ExecContext(ctx, `
			UPDATE group_members gm
			SET role = 'creator'
			FROM (
				SELECT DISTINCT ON (chat_id) chat_id, member_id
				FROM group_members
				WHERE chat_id = ANY($1)
				ORDER BY chat_id, joined_at ASC
			) picked
			WHERE gm.chat_id = picked.chat_id
			  AND gm.member_id = picked.member_id
			  AND NOT EXISTS (
				SELECT 1 FROM group_members c
				WHERE c.chat_id = picked.chat_id AND c.role = 'creator'
			  )
		`, chatIDs); err != nil {
			metrics.ObserveDB("user_delete_account", time.Since(start), err)
			return nil, nil, err
		}
	}

	sessionRows, err := tx.QueryContext(ctx, `SELECT id, token FROM sessions WHERE user_id = $1`, userID)
	if err != nil {
		metrics.ObserveDB("user_delete_account", time.Since(start), err)
		return nil, nil, err
	}
	deletedSessionIDs := []int{}
	deletedSessionTokens := []string{}
	for sessionRows.Next() {
		var sessionID int
		var token string
		if err := sessionRows.Scan(&sessionID, &token); err != nil {
			sessionRows.Close()
			metrics.ObserveDB("user_delete_account", time.Since(start), err)
			return nil, nil, err
		}
		deletedSessionIDs = append(deletedSessionIDs, sessionID)
		deletedSessionTokens = append(deletedSessionTokens, token)
	}
	if err := sessionRows.Err(); err != nil {
		sessionRows.Close()
		metrics.ObserveDB("user_delete_account", time.Since(start), err)
		return nil, nil, err
	}
	sessionRows.Close()

	for _, query := range []string{
		`DELETE FROM push_devices WHERE user_id = $1`,
		`DELETE FROM sessions WHERE user_id = $1`,
		`DELETE FROM keys WHERE user_id = $1`,
		`DELETE FROM user_blocks WHERE blocker_id = $1 OR blocked_id = $1`,
		`DELETE FROM reports WHERE reporter_id = $1 OR reported_user_id = $1`,
		`DELETE FROM message_deletions WHERE user_id = $1`,
		`DELETE FROM chat_deletions WHERE user_id = $1`,
		`DELETE FROM users WHERE id = $1`,
	} {
		if _, err := tx.ExecContext(ctx, query, userID); err != nil {
			metrics.ObserveDB("user_delete_account", time.Since(start), err)
			return nil, nil, err
		}
	}

	err = tx.Commit()
	metrics.ObserveDB("user_delete_account", time.Since(start), err)
	if err != nil {
		return nil, nil, err
	}

	if deletedUser.ID != 0 {
		r.bumpUser(ctx, &deletedUser)
	} else {
		r.bumpUserScopes(ctx, userIDScope(userID))
	}
	r.cache.Bump(ctx, "keys", "user:"+strconv.Itoa(userID))
	r.cache.Bump(ctx, "push", "user:"+strconv.Itoa(userID))
	r.cache.Bump(ctx, "session", "user:"+strconv.Itoa(userID))
	r.cache.Bump(ctx, "session", "list")
	for _, token := range deletedSessionTokens {
		r.cache.Bump(ctx, "session", "token:"+token)
	}
	for _, sessionID := range deletedSessionIDs {
		r.cache.Bump(ctx, "session", "id:"+strconv.Itoa(sessionID))
	}

	groupScopes := make([]string, 0, len(memberChatIDs)+len(creatorChatIDs))
	seenGroup := make(map[int]bool)
	for _, chatID := range append(append([]int{}, memberChatIDs...), creatorChatIDs...) {
		if seenGroup[chatID] {
			continue
		}
		seenGroup[chatID] = true
		groupScopes = append(groupScopes, "chat:"+strconv.Itoa(chatID))
	}
	r.cache.BumpMany(ctx, "group", groupScopes)

	chatScopes := make([]string, 0, len(deletedChatIDs)+len(creatorChatIDs))
	seenChat := make(map[int]bool)
	for _, chatID := range append(append([]int{}, deletedChatIDs...), creatorChatIDs...) {
		if seenChat[chatID] {
			continue
		}
		seenChat[chatID] = true
		chatScopes = append(chatScopes, "id:"+strconv.Itoa(chatID))
	}
	r.cache.BumpMany(ctx, "chat", chatScopes)

	messageScopes := make([]string, 0, len(messageIDs))
	for _, messageID := range messageIDs {
		messageScopes = append(messageScopes, "id:"+strconv.Itoa(messageID))
	}
	r.cache.BumpMany(ctx, "message", messageScopes)

	muteScopes := make([]string, 0, len(muteUserIDs)+len(deletedChatIDs)+len(userMutedChatIDs)+1)
	seenMute := make(map[string]bool)
	addMuteScope := func(scope string) {
		if seenMute[scope] {
			return
		}
		seenMute[scope] = true
		muteScopes = append(muteScopes, scope)
	}
	addMuteScope("user:" + strconv.Itoa(userID))
	for _, id := range muteUserIDs {
		addMuteScope("user:" + strconv.Itoa(id))
	}
	for _, chatID := range append(append([]int{}, deletedChatIDs...), userMutedChatIDs...) {
		addMuteScope("chat:" + strconv.Itoa(chatID))
	}
	r.cache.BumpMany(ctx, "mute", muteScopes)

	pinScopes := make([]string, 0, len(pinUserIDs)+1)
	seenPin := make(map[int]bool)
	seenPin[userID] = true
	pinScopes = append(pinScopes, "user:"+strconv.Itoa(userID))
	for _, id := range pinUserIDs {
		if seenPin[id] {
			continue
		}
		seenPin[id] = true
		pinScopes = append(pinScopes, "user:"+strconv.Itoa(id))
	}
	r.cache.BumpMany(ctx, "pin", pinScopes)

	blockScopes := make([]string, 0, len(blockPeerIDs)+1)
	seenBlock := make(map[int]bool)
	seenBlock[userID] = true
	blockScopes = append(blockScopes, "user:"+strconv.Itoa(userID))
	for _, id := range blockPeerIDs {
		if seenBlock[id] {
			continue
		}
		seenBlock[id] = true
		blockScopes = append(blockScopes, "user:"+strconv.Itoa(id))
	}
	r.cache.BumpMany(ctx, "block", blockScopes)

	chatDataScopes := make([]string, 0, len(deletedChatIDs)+len(creatorChatIDs)+len(userReadStateChatIDs))
	seenChatData := make(map[int]bool, cap(chatDataScopes))
	addChatDataScope := func(ids []int) {
		for _, chatID := range ids {
			if seenChatData[chatID] {
				continue
			}
			seenChatData[chatID] = true
			chatDataScopes = append(chatDataScopes, "chat:"+strconv.Itoa(chatID))
		}
	}
	addChatDataScope(deletedChatIDs)
	addChatDataScope(creatorChatIDs)
	addChatDataScope(userReadStateChatIDs)
	r.cache.BumpMany(ctx, "chatdata", chatDataScopes)

	return deletedChatIDs, affectedPeerIDs, nil
}
