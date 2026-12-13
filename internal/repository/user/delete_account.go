package user

import (
	"context"
	"database/sql"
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

	for _, chatID := range creatorChatIDs {
		var newCreatorID int
		err := tx.QueryRowContext(ctx, `
			SELECT member_id FROM group_members
			WHERE chat_id = $1
			ORDER BY joined_at ASC
			LIMIT 1
		`, chatID).Scan(&newCreatorID)
		if err == sql.ErrNoRows {
			if _, err := tx.ExecContext(ctx, `DELETE FROM messages WHERE chat_id = $1`, chatID); err != nil {
				metrics.ObserveDB("user_delete_account", time.Since(start), err)
				return nil, nil, err
			}
			if _, err := tx.ExecContext(ctx, `DELETE FROM group_encrypted_keys WHERE chat_id = $1`, chatID); err != nil {
				metrics.ObserveDB("user_delete_account", time.Since(start), err)
				return nil, nil, err
			}
			if _, err := tx.ExecContext(ctx, `DELETE FROM chats WHERE id = $1`, chatID); err != nil {
				metrics.ObserveDB("user_delete_account", time.Since(start), err)
				return nil, nil, err
			}
			continue
		}
		if err != nil {
			metrics.ObserveDB("user_delete_account", time.Since(start), err)
			return nil, nil, err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE group_members SET role = 'creator' WHERE chat_id = $1 AND member_id = $2`, chatID, newCreatorID); err != nil {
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
