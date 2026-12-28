package chat

type ChatApp struct {
	chats    ChatRepo
	messages MessageRepo
	mutes    ChatMuteRepo
	pins     ChatPinRepo
	blocks   BlockRepo
}

func NewChatApp(chats ChatRepo, messages MessageRepo, mutes ChatMuteRepo, pins ChatPinRepo, blocks BlockRepo) *ChatApp {
	return &ChatApp{
		chats:    chats,
		messages: messages,
		mutes:    mutes,
		pins:     pins,
		blocks:   blocks,
	}
}
