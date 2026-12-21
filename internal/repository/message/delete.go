package message

import (
	"database/sql"
	"errors"
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *MessageRepo) Delete(chatID, messageID, userID int, forEveryone bool) (*domain.MessageDeletion, bool, error) {
	start := time.Now()

	tx, err := r.db.Beginx()
	if err != nil {
		metrics.ObserveDB("message_delete", time.Since(start), err)
		return nil, false, err
	}
	defer tx.Rollback()

	var deletion domain.MessageDeletion
	created := false

	selectDeletion := `SELECT id, chat_id, message_id, user_id, user_id = 0 AS for_everyone, deleted_at
		FROM message_deletions
		WHERE message_id = $1 AND user_id = $2`

	if forEveryone {
		result, err := tx.Exec(`
			INSERT INTO message_deletions (chat_id, message_id, user_id)
			VALUES ($1, $2, 0)
			ON CONFLICT (message_id, user_id) DO NOTHING
		`, chatID, messageID)
		if err != nil {
			metrics.ObserveDB("message_delete", time.Since(start), err)
			return nil, false, err
		}

		affected, err := result.RowsAffected()
		if err != nil {
			metrics.ObserveDB("message_delete", time.Since(start), err)
			return nil, false, err
		}
		created = affected > 0

		if err := tx.Get(&deletion, selectDeletion, messageID, 0); err != nil {
			metrics.ObserveDB("message_delete", time.Since(start), err)
			return nil, false, err
		}

		if _, err := tx.Exec(`
			UPDATE messages
			SET ciphertext = '', nonce = '', salt = ''
			WHERE id = $1 AND chat_id = $2
		`, messageID, chatID); err != nil {
			metrics.ObserveDB("message_delete", time.Since(start), err)
			return nil, false, err
		}

		if _, err := tx.Exec(`
			UPDATE chat_read_state s
			SET last_read_message_id = (
				SELECT m.id
				FROM messages m
				WHERE m.chat_id = s.chat_id
					AND m.id < s.last_read_message_id
					AND NOT EXISTS (
						SELECT 1 FROM message_deletions d
						WHERE d.message_id = m.id AND (d.user_id = 0 OR d.user_id = s.user_id)
					)
					AND m.id > COALESCE((
						SELECT cd.last_message_id FROM chat_deletions cd
						WHERE cd.chat_id = s.chat_id AND cd.user_id = s.user_id
					), 0)
				ORDER BY m.id DESC
				LIMIT 1
			)
			WHERE s.chat_id = $1 AND s.last_read_message_id = $2
		`, chatID, messageID); err != nil {
			metrics.ObserveDB("message_delete", time.Since(start), err)
			return nil, false, err
		}
	} else {
		err := tx.Get(&deletion, selectDeletion, messageID, 0)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			metrics.ObserveDB("message_delete", time.Since(start), err)
			return nil, false, err
		}

		if errors.Is(err, sql.ErrNoRows) {
			result, err := tx.Exec(`
				INSERT INTO message_deletions (chat_id, message_id, user_id)
				VALUES ($1, $2, $3)
				ON CONFLICT (message_id, user_id) DO NOTHING
			`, chatID, messageID, userID)
			if err != nil {
				metrics.ObserveDB("message_delete", time.Since(start), err)
				return nil, false, err
			}

			affected, err := result.RowsAffected()
			if err != nil {
				metrics.ObserveDB("message_delete", time.Since(start), err)
				return nil, false, err
			}
			created = affected > 0

			if err := tx.Get(&deletion, selectDeletion, messageID, userID); err != nil {
				metrics.ObserveDB("message_delete", time.Since(start), err)
				return nil, false, err
			}

			if _, err := tx.Exec(`
				UPDATE chat_read_state s
				SET last_read_message_id = (
					SELECT m.id
					FROM messages m
					WHERE m.chat_id = s.chat_id
						AND m.id < s.last_read_message_id
						AND NOT EXISTS (
							SELECT 1 FROM message_deletions d
							WHERE d.message_id = m.id AND (d.user_id = 0 OR d.user_id = s.user_id)
						)
						AND m.id > COALESCE((
							SELECT cd.last_message_id FROM chat_deletions cd
							WHERE cd.chat_id = s.chat_id AND cd.user_id = s.user_id
						), 0)
					ORDER BY m.id DESC
					LIMIT 1
				)
				WHERE s.chat_id = $1 AND s.user_id = $2 AND s.last_read_message_id = $3
			`, chatID, userID, messageID); err != nil {
				metrics.ObserveDB("message_delete", time.Since(start), err)
				return nil, false, err
			}
		}
	}

	err = tx.Commit()
	metrics.ObserveDB("message_delete", time.Since(start), err)
	if err != nil {
		return nil, false, err
	}

	if created {
		r.cache.Bump(nil, "message", "id:"+strconv.Itoa(messageID))
		r.bumpChatData(chatID)
	}

	return &deletion, created, nil
}
