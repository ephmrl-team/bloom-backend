package domain

type SocketChatEvent struct {
	Type   string `json:"type"`
	ChatID int    `json:"chat_id"`
}
