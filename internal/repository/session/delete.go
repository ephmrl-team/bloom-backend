package session

import (
	"database/sql"
	"errors"
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/metrics"
)

func (r *SessionRepo) Delete(id int) error {
	query := `DELETE FROM sessions WHERE id = $1 RETURNING token, user_id`

	start := time.Now()

	var token string
	var userID int
	err := r.db.QueryRow(query, id).Scan(&token, &userID)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}

	duration := time.Since(start)
	metrics.ObserveDB("session_delete", duration, err)

	if err != nil {
		return err
	}

	r.cache.Bump(nil, "session", "token:"+token)
	r.cache.Bump(nil, "session", "id:"+strconv.Itoa(id))
	r.cache.Bump(nil, "session", "user:"+strconv.Itoa(userID))
	r.cache.Bump(nil, "session", "list")
	return nil
}
