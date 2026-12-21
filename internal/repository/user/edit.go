package user

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *UserRepo) Edit(user *domain.User) error {
	start := time.Now()

	var oldUsername string
	err := r.db.Get(&oldUsername, `SELECT username FROM users WHERE id = $1`, user.ID)
	if err != nil {
		metrics.ObserveDB("user_edit", time.Since(start), err)
		return err
	}

	query := `
        UPDATE users
        SET username = $1,
			display_name = $2,
			description = $3
        WHERE id = $4
        RETURNING id, public_id, auth_lookup_id, username, display_name, description, date
    `

	var updated domain.User
	err = r.db.Get(&updated, query, user.Username, user.DisplayName, user.Description, user.ID)

	duration := time.Since(start)

	metrics.ObserveDB("user_edit", duration, err)

	if err != nil {
		return err
	}

	r.bumpUserScopes(nil,
		userIDScope(updated.ID),
		userPublicScope(updated.PublicID),
		userUsernameScope(oldUsername),
		userUsernameScope(updated.Username),
		userAuthScope(updated.AuthLookupID),
	)
	return nil
}
