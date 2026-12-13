package domain

type UserBlockState struct {
	UserID    string `json:"user_id"`
	IsBlocked bool   `json:"is_blocked"`
}

type UserBlockInfo struct {
	BlockedByMe   bool `json:"is_blocked_by_me"`
	BlockedByPeer bool `json:"is_blocked_by_peer"`
}
