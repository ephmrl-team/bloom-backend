package chat

type ChatApp struct {
	chats      ChatRepo
	messages   MessageRepo
	mutes      ChatMuteRepo
	pins       ChatPinRepo
	blocks     BlockRepo
	wallpapers ChatWallpaperRepo
	uploads    MediaUploads
}

func NewChatApp(
	chats ChatRepo,
	messages MessageRepo,
	mutes ChatMuteRepo,
	pins ChatPinRepo,
	blocks BlockRepo,
	wallpapers ChatWallpaperRepo,
	uploads MediaUploads,
) *ChatApp {
	return &ChatApp{
		chats:      chats,
		messages:   messages,
		mutes:      mutes,
		pins:       pins,
		blocks:     blocks,
		wallpapers: wallpapers,
		uploads:    uploads,
	}
}
