package domain

import "time"

type PushDevice struct {
	ID          int       `db:"id" json:"id"`
	UserID      int       `db:"user_id" json:"user_id"`
	Token       string    `db:"token" json:"token"`
	Platform    string    `db:"platform" json:"platform"`
	Environment string    `db:"environment" json:"environment"`
	SessionID   *int      `db:"session_id" json:"-"`
	CreatedAt   time.Time `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time `db:"updated_at" json:"updated_at"`
}

type RegisterPushTokenRequest struct {
	Token       string `json:"token"`
	Platform    string `json:"platform"`
	Environment string `json:"environment"`
}

type UnregisterPushTokenRequest struct {
	Token string `json:"token"`
}
