package groupmember

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *GroupMemberRepo) Create(ctx context.Context, chatID int, invitedByID int, member *domain.GroupMember) error {
	start := time.Now()

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		metrics.ObserveDB("group_member_create_begin", time.Since(start), err)
		return err
	}

	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	handshakeJSON, err := json.Marshal(member.Handshake)
	if err != nil {
		return err
	}

	memberQuery := `
		INSERT INTO group_members (chat_id, member_id, invited_by_id, handshake, role)
		VALUES ($1, $2, $3, $4, $5)
	`
	role := "member"
	if member.Role != "" {
		role = member.Role
	}

	_, err = tx.ExecContext(ctx, memberQuery, chatID, member.MemberID, invitedByID, handshakeJSON, role)
	if err != nil {
		return err
	}

	keyQuery := `
		INSERT INTO group_encrypted_keys (chat_id, member_id, version, ciphertext, nonce, salt)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err = tx.ExecContext(ctx, keyQuery,
		chatID,
		member.MemberID,
		member.EncryptedGroupKey.Version,
		member.EncryptedGroupKey.Ciphertext,
		member.EncryptedGroupKey.Nonce,
		member.EncryptedGroupKey.Salt,
	)
	if err != nil {
		return err
	}

	err = tx.Commit()

	duration := time.Since(start)
	metrics.ObserveDB("group_member_create", duration, err)
	if err == nil {
		r.cache.Bump(ctx, "group", "chat:"+strconv.Itoa(chatID))
	}

	return err
}

func (r *GroupMemberRepo) CreateMany(ctx context.Context, chatID int, invitedByID int, members []domain.GroupMember) error {
	if len(members) == 0 {
		return nil
	}

	start := time.Now()

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		metrics.ObserveDB("group_member_create_many_begin", time.Since(start), err)
		return err
	}

	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	memberPlaceholders := make([]string, 0, len(members))
	memberArgs := make([]any, 0, len(members)*5)

	for i := range members {
		member := &members[i]

		handshakeJSON, errMarshal := json.Marshal(member.Handshake)
		if errMarshal != nil {
			err = errMarshal
			return err
		}

		role := "member"
		if member.Role != "" {
			role = member.Role
		}

		base := len(memberArgs)
		memberPlaceholders = append(memberPlaceholders, fmt.Sprintf("($%d,$%d,$%d,$%d,$%d)", base+1, base+2, base+3, base+4, base+5))
		memberArgs = append(memberArgs, chatID, member.MemberID, invitedByID, handshakeJSON, role)
	}

	memberQuery := `INSERT INTO group_members (chat_id, member_id, invited_by_id, handshake, role) VALUES ` + strings.Join(memberPlaceholders, ",")
	if _, err = tx.ExecContext(ctx, memberQuery, memberArgs...); err != nil {
		return err
	}

	keyPlaceholders := make([]string, 0, len(members))
	keyArgs := make([]any, 0, len(members)*6)

	for i := range members {
		member := &members[i]
		base := len(keyArgs)
		keyPlaceholders = append(keyPlaceholders, fmt.Sprintf("($%d,$%d,$%d,$%d,$%d,$%d)", base+1, base+2, base+3, base+4, base+5, base+6))
		keyArgs = append(keyArgs,
			chatID,
			member.MemberID,
			member.EncryptedGroupKey.Version,
			member.EncryptedGroupKey.Ciphertext,
			member.EncryptedGroupKey.Nonce,
			member.EncryptedGroupKey.Salt,
		)
	}

	keyQuery := `INSERT INTO group_encrypted_keys (chat_id, member_id, version, ciphertext, nonce, salt) VALUES ` + strings.Join(keyPlaceholders, ",")
	if _, err = tx.ExecContext(ctx, keyQuery, keyArgs...); err != nil {
		return err
	}

	err = tx.Commit()

	duration := time.Since(start)
	metrics.ObserveDB("group_member_create_many", duration, err)
	if err == nil {
		r.cache.Bump(ctx, "group", "chat:"+strconv.Itoa(chatID))
	}

	return err
}
