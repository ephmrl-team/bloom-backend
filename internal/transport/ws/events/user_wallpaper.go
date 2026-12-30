package events

import (
	"encoding/json"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/transport/ws/types"
)

func SendUserWallpaper(hub *types.Hub, userID int, event *domain.ChatWallpaperEvent) {
	if event == nil {
		return
	}
	event.Type = "user.wallpaper"
	b, err := json.Marshal(event)
	if err != nil {
		return
	}
	hub.SendToUser(userID, b)
}
