package user

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (a *UserApp) DeleteWallpaper(ctx context.Context, userID int) (*domain.ChatWallpaperEvent, error) {
	ref, err := a.users.DeleteWallpaper(userID)
	if err != nil {
		logger.LogError(err.Error(), "user-app")
		return nil, domain.Failed("failed to delete wallpaper")
	}
	if ref != nil && a.mediaUploads != nil {
		a.mediaUploads.DeleteUploads(ctx, []domain.MediaUploadRef{*ref})
	}
	return &domain.ChatWallpaperEvent{
		Type:      "user.wallpaper",
		Scope:     domain.WallpaperScopeGlobal,
		UpdatedAt: time.Now().UTC(),
		Cleared:   true,
	}, nil
}
