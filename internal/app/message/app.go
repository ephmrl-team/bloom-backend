package message

type MessageApp struct {
	messages MessageRepo
	chats    ChatApp
	blocks   BlockRepo
}

func NewMessageApp(
	messages MessageRepo,
	chats ChatApp,
	blocks BlockRepo,
) *MessageApp {
	return &MessageApp{
		messages: messages,
		chats:    chats,
		blocks:   blocks,
	}
}
