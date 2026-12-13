package chat

type ChatApp struct {
	chats    ChatRepo
	groups   GroupMemberRepo
	messages MessageRepo
	mutes    ChatMuteRepo
	pins     ChatPinRepo
	blocks   BlockRepo
}

func NewChatApp(chats ChatRepo, groups GroupMemberRepo, messages MessageRepo, mutes ChatMuteRepo, pins ChatPinRepo, blocks BlockRepo) *ChatApp {
	return &ChatApp{
		chats:    chats,
		groups:   groups,
		messages: messages,
		mutes:    mutes,
		pins:     pins,
		blocks:   blocks,
	}
}
