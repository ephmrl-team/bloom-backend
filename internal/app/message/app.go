package message

type MessageApp struct {
	messages MessageRepo
	chats    ChatApp
	blocks   BlockRepo
	activity ActivityTracker
}

func NewMessageApp(
	messages MessageRepo,
	chats ChatApp,
	blocks BlockRepo,
	activity ActivityTracker,
) *MessageApp {
	return &MessageApp{
		messages: messages,
		chats:    chats,
		blocks:   blocks,
		activity: activity,
	}
}
