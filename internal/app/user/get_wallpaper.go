package user

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (a *UserApp) GetWallpaper(ctx context.Context, userID int) (*domain.ChatWallpaperEvent, error) {
	wallpaper, err := a.users.GetWallpaper(userID)
	if err != nil {
		logger.LogError(err.Error(), "user-app")
		return nil, domain.Failed("failed to load wallpaper")
	}
	if wallpaper == nil {
		return &domain.ChatWallpaperEvent{
			Type:      "user.wallpaper",
			Scope:     domain.WallpaperScopeGlobal,
			UpdatedAt: time.Now().UTC(),
			Cleared:   true,
		}, nil
	}
	return &domain.ChatWallpaperEvent{
		Type:      "user.wallpaper",
		Scope:     domain.WallpaperScopeGlobal,
		Payload:   wallpaper.Payload,
		UpdatedAt: wallpaper.UpdatedAt,
	}, nil
}
