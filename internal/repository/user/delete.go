package user

import (
	"database/sql"
	"errors"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *UserRepo) Delete(id int) error {
	query := `DELETE FROM users WHERE id = $1 RETURNING id, public_id, auth_lookup_id, username`

	start := time.Now()

	var deleted domain.User
	err := r.db.Get(&deleted, query, id)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}

	duration := time.Since(start)

	metrics.ObserveDB("user_delete", duration, err)

	if err != nil {
		return err
	}

	if deleted.ID != 0 {
		r.bumpUser(nil, &deleted)
	}
	return nil
}
