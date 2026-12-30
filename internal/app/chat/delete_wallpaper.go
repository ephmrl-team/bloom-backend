package chat

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (c *ChatApp) DeleteChatWallpaper(ctx context.Context, userID, chatID int, scope string) (*domain.ChatWallpaperEvent, []int, error) {
	scope, err := normalizeWallpaperScope(scope)
	if err != nil {
		return nil, nil, err
	}
	chat, err := c.GetChatByID(ctx, userID, chatID)
	if err != nil {
		return nil, nil, err
	}

	var ref *domain.MediaUploadRef
	if scope == domain.WallpaperScopeShared {
		ref, err = c.wallpapers.DeleteSharedWallpaper(chatID)
	} else {
		ref, err = c.wallpapers.DeleteLocalWallpaper(chatID, userID)
	}
	if err != nil {
		logger.LogError(err.Error(), "chat-app")
		return nil, nil, domain.Failed("failed to delete wallpaper")
	}
	if ref != nil && c.uploads != nil {
		c.uploads.DeleteUploads(ctx, []domain.MediaUploadRef{*ref})
	}

	return &domain.ChatWallpaperEvent{
		Type:      "chat.wallpaper",
		ChatID:    chatID,
		Scope:     scope,
		UpdatedAt: time.Now().UTC(),
		Cleared:   true,
	}, wallpaperRecipients(chat, userID, scope), nil
}
