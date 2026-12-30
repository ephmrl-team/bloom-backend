package domain

type ChatState struct {
	Chat         *Chat
	Mute         *ChatMuteInfo
	Pin          *ChatPinInfo
	ReadInfo     *ChatReadInfo
	PeerReadInfo *ChatReadInfo
	BlockInfo    *UserBlockInfo

	SharedWallpaper *ChatWallpaper
	LocalWallpaper  *ChatWallpaper
}
