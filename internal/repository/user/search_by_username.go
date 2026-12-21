package user

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *UserRepo) SearchUsersByUsername(query string, limit, offset int) ([]*domain.User, error) {
	sqlQuery := `
    SELECT id, public_id, auth_lookup_id, username, display_name, description, avatar, avatar_thumbhash, ml_kem_public_key, ecdh_public_key, ed_public_key, date, banned_at
    FROM users
    WHERE
        username <> ''
        AND ml_kem_public_key IS NOT NULL AND ml_kem_public_key <> ''
        AND ecdh_public_key IS NOT NULL AND ecdh_public_key <> ''
        AND ed_public_key IS NOT NULL AND ed_public_key <> ''
        AND lower(username) LIKE lower($1) || '%'
        AND (username <> public_id OR char_length($1) >= 5)
        AND banned_at IS NULL
    ORDER BY
        CASE WHEN lower(username) = lower($1) THEN 0 ELSE 1 END,
        CASE WHEN username <> public_id THEN 0 ELSE 1 END,
        username
    LIMIT $2 OFFSET $3;
	`

	start := time.Now()

	rows, err := r.db.Query(sqlQuery, query, limit, offset)

	duration := time.Since(start)

	metrics.ObserveDB("users_search_by_username", duration, err)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := make([]*domain.User, 0)

	for rows.Next() {
		var user domain.User
		if err := rows.Scan(&user.ID, &user.PublicID, &user.AuthLookupID, &user.Username, &user.DisplayName, &user.Description, &user.Avatar, &user.AvatarThumbhash, &user.MlKemPublicKey, &user.EcdhPublicKey, &user.EdPublicKey, &user.Date, &user.BannedAt); err != nil {
			return nil, err
		}
		users = append(users, &user)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}
