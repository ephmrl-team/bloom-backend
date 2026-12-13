package message

type MessageApp struct {
	messages MessageRepo
	groups   GroupMemberRepo
	chats    ChatApp
	blocks   BlockRepo
}

func NewMessageApp(
	messages MessageRepo,
	groups GroupMemberRepo,
	chats ChatApp,
	blocks BlockRepo,
) *MessageApp {
	return &MessageApp{
		messages: messages,
		groups:   groups,
		chats:    chats,
		blocks:   blocks,
	}
}
