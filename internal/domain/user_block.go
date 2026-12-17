package domain

type UserBlockState struct {
	UserID    string `json:"user_id"`
	IsBlocked bool   `json:"is_blocked"`
}

type UserBlockInfo struct {
	BlockedByMe   bool `db:"blocked_by_me" json:"is_blocked_by_me"`
	BlockedByPeer bool `db:"blocked_by_peer" json:"is_blocked_by_peer"`
}
