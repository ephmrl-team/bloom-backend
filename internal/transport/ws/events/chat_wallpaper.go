package events

import (
	"encoding/json"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/transport/ws/types"
)

func SendChatWallpaper(hub *types.Hub, recipientID int, event *domain.ChatWallpaperEvent) {
	if event == nil {
		return
	}
	event.Type = "chat.wallpaper"
	b, err := json.Marshal(event)
	if err != nil {
		return
	}
	hub.SendToUser(recipientID, b)
}
