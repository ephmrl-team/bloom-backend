package domain

type SocketChatPresence struct {
	Type   string `json:"type"`
	ChatID int    `json:"chat_id"`
}
