package user

import (
	"context"
	"database/sql"
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *UserRepo) RotateRecoveryKey(
	ctx context.Context,
	userID, currentSessionID int,
	oldAuthLookupID, newAuthLookupID string,
	key *domain.EncryptedKeys,
) ([]int, error) {
	start := time.Now()

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		metrics.ObserveDB("user_rotate_recovery_key", time.Since(start), err)
		return nil, err
	}
	defer tx.Rollback()

	var updatedUser domain.User
	err = tx.GetContext(
		ctx,
		&updatedUser,
		`UPDATE users SET auth_lookup_id = $1 WHERE id = $2 AND auth_lookup_id = $3 RETURNING id, public_id, auth_lookup_id, username`,
		newAuthLookupID,
		userID,
		oldAuthLookupID,
	)
	metrics.ObserveDB("user_rotate_recovery_key_update_lookup", time.Since(start), err)
	if err != nil {
		return nil, err
	}

	result, err := tx.ExecContext(
		ctx,
		`UPDATE keys SET version = $1, ciphertext = $2, nonce = $3, salt = $4, signature = $5 WHERE user_id = $6 AND type = 'master'`,
		key.Version,
		key.Ciphertext,
		key.Nonce,
		key.Salt,
		key.Signature,
		userID,
	)
	metrics.ObserveDB("user_rotate_recovery_key_update_master_key", time.Since(start), err)
	if err != nil {
		return nil, err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if affected != 1 {
		return nil, sql.ErrNoRows
	}

	rows, err := tx.QueryContext(
		ctx,
		`DELETE FROM sessions WHERE user_id = $1 AND id <> $2 RETURNING id, token`,
		userID,
		currentSessionID,
	)
	metrics.ObserveDB("user_rotate_recovery_key_delete_sessions", time.Since(start), err)
	if err != nil {
		return nil, err
	}

	deletedSessionIDs := make([]int, 0)
	deletedSessionTokens := make([]string, 0)
	for rows.Next() {
		var sessionID int
		var token string
		if err := rows.Scan(&sessionID, &token); err != nil {
			rows.Close()
			return nil, err
		}
		deletedSessionIDs = append(deletedSessionIDs, sessionID)
		deletedSessionTokens = append(deletedSessionTokens, token)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	if err := tx.Commit(); err != nil {
		metrics.ObserveDB("user_rotate_recovery_key", time.Since(start), err)
		return nil, err
	}
	metrics.ObserveDB("user_rotate_recovery_key", time.Since(start), nil)

	r.bumpUserScopes(ctx,
		userIDScope(updatedUser.ID),
		userPublicScope(updatedUser.PublicID),
		userUsernameScope(updatedUser.Username),
		userAuthScope(oldAuthLookupID),
		userAuthScope(updatedUser.AuthLookupID),
	)
	r.cache.Bump(ctx, "keys", "user:"+strconv.Itoa(userID))
	r.cache.Bump(ctx, "session", "user:"+strconv.Itoa(userID))
	r.cache.Bump(ctx, "session", "list")
	for _, token := range deletedSessionTokens {
		r.cache.Bump(ctx, "session", "token:"+token)
	}
	for _, sessionID := range deletedSessionIDs {
		r.cache.Bump(ctx, "session", "id:"+strconv.Itoa(sessionID))
	}

	return deletedSessionIDs, nil
}
