package chat

import (
	"context"
	"strings"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (c *ChatApp) SetChatWallpaper(ctx context.Context, userID, chatID int, scope, payload string, uploadID int64) (*domain.ChatWallpaperEvent, []int, error) {
	scope, err := normalizeWallpaperScope(scope)
	if err != nil {
		return nil, nil, err
	}
	if strings.TrimSpace(payload) == "" || len(payload) > domain.MaxWallpaperPayloadSize {
		return nil, nil, domain.InvalidData("invalid wallpaper payload")
	}
	if uploadID <= 0 {
		return nil, nil, domain.InvalidData("invalid upload id")
	}

	chat, err := c.GetChatByID(ctx, userID, chatID)
	if err != nil {
		return nil, nil, err
	}
	if c.uploads != nil {
		if err := c.uploads.ValidateUpload(ctx, userID, uploadID); err != nil {
			return nil, nil, err
		}
	}

	now := time.Now().UTC()
	var wallpaper *domain.ChatWallpaper
	var oldRef *domain.MediaUploadRef
	if scope == domain.WallpaperScopeShared {
		wallpaper, oldRef, err = c.wallpapers.SetSharedWallpaper(chatID, userID, uploadID, payload, now)
	} else {
		wallpaper, oldRef, err = c.wallpapers.SetLocalWallpaper(chatID, userID, uploadID, payload, now)
	}
	if err != nil {
		logger.LogError(err.Error(), "chat-app")
		return nil, nil, domain.Failed("failed to set wallpaper")
	}
	if oldRef != nil && oldRef.UploadID != uploadID && c.uploads != nil {
		c.uploads.DeleteUploads(ctx, []domain.MediaUploadRef{*oldRef})
	}

	return &domain.ChatWallpaperEvent{
		Type:      "chat.wallpaper",
		ChatID:    chatID,
		Scope:     scope,
		Payload:   wallpaper.Payload,
		UpdatedAt: wallpaper.UpdatedAt,
	}, wallpaperRecipients(chat, userID, scope), nil
}

func normalizeWallpaperScope(scope string) (string, error) {
	scope = strings.ToLower(strings.TrimSpace(scope))
	if scope != domain.WallpaperScopeShared && scope != domain.WallpaperScopeLocal {
		return "", domain.InvalidData("invalid wallpaper scope")
	}
	return scope, nil
}

func wallpaperRecipients(chat *domain.Chat, userID int, scope string) []int {
	if scope != domain.WallpaperScopeShared {
		return []int{userID}
	}
	recipientIDs := make([]int, 0, len(chat.Members))
	for _, member := range chat.Members {
		recipientIDs = append(recipientIDs, member.ID)
	}
	return recipientIDs
}
