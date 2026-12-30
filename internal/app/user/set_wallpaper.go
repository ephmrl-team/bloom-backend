package user

import (
	"context"
	"strings"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (a *UserApp) SetWallpaper(ctx context.Context, userID int, payload string, uploadID int64) (*domain.ChatWallpaperEvent, error) {
	if strings.TrimSpace(payload) == "" || len(payload) > domain.MaxWallpaperPayloadSize {
		return nil, domain.InvalidData("invalid wallpaper payload")
	}
	if uploadID <= 0 {
		return nil, domain.InvalidData("invalid upload id")
	}
	if a.mediaUploads != nil {
		if err := a.mediaUploads.ValidateUpload(ctx, userID, uploadID); err != nil {
			return nil, err
		}
	}
	wallpaper, oldRef, err := a.users.SetWallpaper(userID, uploadID, payload, time.Now().UTC())
	if err != nil {
		logger.LogError(err.Error(), "user-app")
		return nil, domain.Failed("failed to set wallpaper")
	}
	if oldRef != nil && oldRef.UploadID != uploadID && a.mediaUploads != nil {
		a.mediaUploads.DeleteUploads(ctx, []domain.MediaUploadRef{*oldRef})
	}
	return &domain.ChatWallpaperEvent{
		Type:      "user.wallpaper",
		Scope:     domain.WallpaperScopeGlobal,
		Payload:   wallpaper.Payload,
		UpdatedAt: wallpaper.UpdatedAt,
	}, nil
}
