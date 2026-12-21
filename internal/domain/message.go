package domain

const MaxMessageCiphertextSize = 128 << 10

type Message struct {
	ID              int     `db:"id" json:"id"`
	Version         string  `db:"version" json:"version"`
	Ciphertext      string  `db:"ciphertext" json:"ciphertext"`
	Nonce           string  `db:"nonce" json:"nonce"`
	Salt            string  `db:"salt" json:"salt"`
	ChatID          int     `db:"chat_id" json:"chat_id"`
	AuthorID        *int    `db:"author_id" json:"-"`
	ReplyTo         *int    `db:"reply_to" json:"reply_to,omitempty"`
	ThreadRootID    *int    `db:"thread_root_id" json:"thread_root_id,omitempty"`
	ClientMessageID *string `db:"client_message_id" json:"client_message_id,omitempty"`
}

type ThreadInfo struct {
	RootID      int `json:"root_id"`
	ReplyCount  int `json:"reply_count"`
	LastReplyID int `json:"last_reply_id"`
}

type MessageWithReply struct {
	Message
	ReplyToMessage *Message    `json:"reply_to,omitempty"`
	Thread         *ThreadInfo `json:"thread,omitempty"`
}

type ThreadMessages struct {
	Root      *MessageWithReply   `json:"root"`
	Replies   []*MessageWithReply `json:"replies"`
	HasBefore bool                `json:"has_before"`
	HasAfter  bool                `json:"has_after"`
}
