package chat

type ChatApp struct {
	chats    ChatRepo
	groups   GroupMemberRepo
	messages MessageRepo
	mutes    ChatMuteRepo
}

func NewChatApp(chats ChatRepo, groups GroupMemberRepo, messages MessageRepo, mutes ChatMuteRepo) *ChatApp {
	return &ChatApp{
		chats:    chats,
		groups:   groups,
		messages: messages,
		mutes:    mutes,
	}
}
