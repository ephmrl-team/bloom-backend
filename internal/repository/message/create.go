package message

import (
	"database/sql"
	"errors"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *MessageRepo) CreateAndMarkRead(message *domain.Message, userID int, readAt time.Time) (*domain.Message, bool, error) {
	query := `
		WITH inserted AS (
			INSERT INTO messages
				(version, ciphertext, nonce, salt, chat_id, author_id, reply_to, thread_root_id, client_message_id)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
			ON CONFLICT (chat_id, client_message_id) DO NOTHING
			RETURNING id, version, ciphertext, nonce, salt, chat_id, author_id, reply_to, thread_root_id, client_message_id
		), read_state AS (
			INSERT INTO chat_read_state (chat_id, user_id, last_read_message_id, last_read_at)
			SELECT inserted.chat_id, $10, inserted.id, $11 FROM inserted
			ON CONFLICT (chat_id, user_id) DO UPDATE SET
				last_read_message_id = GREATEST(
					COALESCE(chat_read_state.last_read_message_id, 0),
					EXCLUDED.last_read_message_id
				),
				last_read_at = CASE
					WHEN EXCLUDED.last_read_message_id >= COALESCE(chat_read_state.last_read_message_id, 0)
					THEN EXCLUDED.last_read_at
					ELSE chat_read_state.last_read_at
				END
		)
		SELECT id, version, ciphertext, nonce, salt, chat_id, author_id, reply_to, thread_root_id, client_message_id
		FROM inserted`

	created := domain.Message{}

	start := time.Now()
	err := r.db.QueryRow(
		query,
		message.Version,
		message.Ciphertext,
		message.Nonce,
		message.Salt,
		message.ChatID,
		nullInt(message.AuthorID),
		nullInt(message.ReplyTo),
		nullInt(message.ThreadRootID),
		nullString(message.ClientMessageID),
		userID,
		readAt,
	).Scan(
		&created.ID,
		&created.Version,
		&created.Ciphertext,
		&created.Nonce,
		&created.Salt,
		&created.ChatID,
		&created.AuthorID,
		&created.ReplyTo,
		&created.ThreadRootID,
		&created.ClientMessageID,
	)
	duration := time.Since(start)
	if err == nil {
		metrics.ObserveDB("message_create", duration, nil)
		r.bumpChatData(message.ChatID)
		return &created, false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		metrics.ObserveDB("message_create", duration, err)
		return nil, false, err
	}

	existing, err := r.getByChatAndClientMessageID(message.ChatID, message.ClientMessageID)
	metrics.ObserveDB("message_create", duration, err)
	if err != nil {
		return nil, false, err
	}

	return existing, true, nil
}

func (r *MessageRepo) getByChatAndClientMessageID(chatID int, clientMessageID *string) (*domain.Message, error) {
	query := `SELECT id, version, ciphertext, nonce, salt, chat_id, author_id, reply_to, thread_root_id, client_message_id
		FROM messages
		WHERE chat_id = $1 AND client_message_id = $2`

	existing := domain.Message{}

	err := r.db.QueryRow(
		query,
		chatID,
		nullString(clientMessageID),
	).Scan(
		&existing.ID,
		&existing.Version,
		&existing.Ciphertext,
		&existing.Nonce,
		&existing.Salt,
		&existing.ChatID,
		&existing.AuthorID,
		&existing.ReplyTo,
		&existing.ThreadRootID,
		&existing.ClientMessageID,
	)
	if err != nil {
		return nil, err
	}

	return &existing, nil
}

func nullInt(i *int) interface{} {
	if i == nil {
		return nil
	}
	return *i
}

func nullString(s *string) interface{} {
	if s == nil || *s == "" {
		return nil
	}
	return *s
}
