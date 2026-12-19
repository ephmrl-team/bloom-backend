package chat

import (
	"encoding/json"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/lib/pq"
)

func (r *ChatRepo) GetByUserID(userID int) ([]*domain.ChatWithLastMessage, error) {
	start := time.Now()

	rows, err := r.db.Query(`
			SELECT id, members, handshake, title, type, created_at
			FROM chats
			WHERE
				(
					(type = 'private' AND EXISTS (
						SELECT 1
						FROM jsonb_array_elements(members) m
						WHERE (m->>'id')::int = $1 -- Приводим JSON-строку к числу и сравниваем инт с интом
					))
					OR
					(type = 'group' AND EXISTS (
						SELECT 1
						FROM group_members gm
						WHERE gm.chat_id = chats.id AND gm.member_id = $1 -- Сравниваем инт с интом
					))
				)
			AND (
				NOT EXISTS (
					SELECT 1 FROM chat_deletions cd
					WHERE cd.chat_id = chats.id AND cd.user_id = $1
				)
				OR EXISTS (
					SELECT 1
					FROM chat_deletions cd
					JOIN messages m ON m.chat_id = cd.chat_id AND m.id > cd.last_message_id
					WHERE cd.chat_id = chats.id AND cd.user_id = $1
						AND NOT EXISTS (
							SELECT 1 FROM message_deletions d
							WHERE d.message_id = m.id AND (d.user_id = 0 OR d.user_id = $1)
						)
				)
			)
		`, userID)

	duration := time.Since(start)

	metrics.ObserveDB("chats_get_with_user_id", duration, err)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	chats := make([]*domain.ChatWithLastMessage, 0)
	rawMembersByChat := make(map[int][]domain.Member)
	memberIDs := make([]int, 0)
	seenMember := make(map[int]bool)
	chatIDs := make([]int, 0)

	for rows.Next() {
		var chat domain.ChatWithLastMessage
		var membersJSON []byte
		var handshakeJSON []byte
		var titlePtr *string

		if err := rows.Scan(&chat.ID, &membersJSON, &handshakeJSON, &titlePtr, &chat.Type, &chat.CreatedAt); err != nil {
			return nil, err
		}

		if titlePtr != nil {
			chat.Title = *titlePtr
		}

		if chat.Type == "private" {
			var rawMembers []domain.Member
			if len(membersJSON) > 0 {
				if err := json.Unmarshal(membersJSON, &rawMembers); err != nil {
					return nil, err
				}
			}

			rawMembersByChat[chat.ID] = rawMembers
			for _, m := range rawMembers {
				if !seenMember[m.ID] {
					seenMember[m.ID] = true
					memberIDs = append(memberIDs, m.ID)
				}
			}

			chat.Members = make([]domain.User, 0, len(rawMembers))

			if len(handshakeJSON) > 0 {
				var hs domain.Handshake
				if err := json.Unmarshal(handshakeJSON, &hs); err == nil {
					chat.Handshake = &hs
				}
			}
		}

		chats = append(chats, &chat)
		chatIDs = append(chatIDs, chat.ID)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()

	if len(chats) == 0 {
		return chats, nil
	}

	if len(memberIDs) > 0 {
		users, err := r.userRepo.GetUsersByIDs(memberIDs)
		if err != nil {
			return nil, err
		}

		usersByID := make(map[int]domain.User, len(users))
		for _, user := range users {
			usersByID[user.ID] = user
		}

		for _, chat := range chats {
			if chat.Type != "private" {
				continue
			}
			for _, m := range rawMembersByChat[chat.ID] {
				if user, ok := usersByID[m.ID]; ok {
					chat.Members = append(chat.Members, user)
				}
			}
		}
	}

	msgStart := time.Now()
	msgRows, err := r.db.Query(`
		SELECT DISTINCT ON (chat_id)
			id, version, ciphertext, nonce, salt, chat_id, reply_to, thread_root_id
		FROM messages
		WHERE chat_id = ANY($1)
			AND NOT EXISTS (
				SELECT 1 FROM message_deletions d
				WHERE d.message_id = messages.id AND (d.user_id = 0 OR d.user_id = $2)
			)
			AND NOT EXISTS (
				SELECT 1 FROM chat_deletions cd
				WHERE cd.chat_id = messages.chat_id
					AND cd.user_id = $2
					AND messages.id <= cd.last_message_id
			)
		ORDER BY chat_id, id DESC
	`, pq.Array(chatIDs), userID)

	metrics.ObserveDB("chats_get_last_messages", time.Since(msgStart), err)

	if err != nil {
		return nil, err
	}
	defer msgRows.Close()

	lastMessages := make(map[int]*domain.Message, len(chatIDs))
	for msgRows.Next() {
		var msg domain.Message
		if err := msgRows.Scan(
			&msg.ID,
			&msg.Version,
			&msg.Ciphertext,
			&msg.Nonce,
			&msg.Salt,
			&msg.ChatID,
			&msg.ReplyTo,
			&msg.ThreadRootID,
		); err != nil {
			return nil, err
		}
		message := msg
		lastMessages[msg.ChatID] = &message
	}

	if err := msgRows.Err(); err != nil {
		return nil, err
	}

	for _, chat := range chats {
		if msg, ok := lastMessages[chat.ID]; ok {
			chat.LastMessage = msg
		}
	}

	return chats, nil
}
