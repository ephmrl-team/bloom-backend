package user

import (
	"context"
	"time"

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
		  AND EXISTS (
			SELECT 1 FROM jsonb_array_elements(c.members) m
			WHERE (m->>'id')::int = $1
		  )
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

	for _, query := range []string{
		`DELETE FROM push_devices WHERE user_id = $1`,
		`DELETE FROM sessions WHERE user_id = $1`,
		`DELETE FROM keys WHERE user_id = $1`,
		`DELETE FROM user_blocks WHERE blocker_id = $1 OR blocked_id = $1`,
		`DELETE FROM reports WHERE reporter_id = $1 OR reported_user_id = $1`,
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
	return deletedChatIDs, affectedPeerIDs, nil
}
