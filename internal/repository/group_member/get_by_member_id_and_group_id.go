package groupmember

import (
	"context"
	"encoding/json"
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/cache"
)

func (r *GroupMemberRepo) GetByMemberAndChatID(ctx context.Context, memberID int, chatID int) (*domain.GroupMember, error) {
	name := "member:" + strconv.Itoa(memberID) + ":chat:" + strconv.Itoa(chatID)
	return cache.Remember(ctx, r.cache, "group", "chat:"+strconv.Itoa(chatID), name, cache.DefaultTTL, func() (*domain.GroupMember, error) {
		start := time.Now()

		query := `
		SELECT
			m.chat_id, m.member_id, m.invited_by_id, m.role, m.joined_at, m.handshake,
			k.version, k.ciphertext, k.nonce, k.salt
		FROM group_members m
		LEFT JOIN group_encrypted_keys k
			ON m.chat_id = k.chat_id AND m.member_id = k.member_id
		WHERE m.member_id = $1 AND m.chat_id = $2
	`

		row := r.db.QueryRowContext(ctx, query, memberID, chatID)

		var m domain.GroupMember
		var handshakeBytes []byte

		err := row.Scan(
			&m.ChatID,
			&m.MemberID,
			&m.InvitedByID,
			&m.Role,
			&m.JoinedAt,
			&handshakeBytes,
			&m.EncryptedGroupKey.Version,
			&m.EncryptedGroupKey.Ciphertext,
			&m.EncryptedGroupKey.Nonce,
			&m.EncryptedGroupKey.Salt,
		)

		metrics.ObserveDB("group_member_get_by_member_and_chat_id", time.Since(start), err)
		if err != nil {
			return nil, err
		}

		if len(handshakeBytes) > 0 {
			if err := json.Unmarshal(handshakeBytes, &m.Handshake); err != nil {
				return nil, err
			}
		}

		return &m, nil
	})
}
