package chat

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

type ChatRepo interface {
	Create(chat *domain.RawChat) (*domain.Chat, error)
	UpdateChat(chat *domain.Chat) error
	GetByID(id int) (*domain.Chat, error)
	GetWithUsers(id, recipient int) (*domain.Chat, error)
	GetByUserID(userID int) ([]*domain.ChatWithLastMessage, error)
	Delete(id int) ([]domain.MediaUploadRef, error)
	DeleteForUser(chatID, userID int) (*domain.ChatDeletion, []domain.MediaUploadRef, error)
	GetMembership(id int) ([]domain.Member, error)
}

type ChatWallpaperRepo interface {
	GetSharedWallpaper(chatID int) (*domain.ChatWallpaper, error)
	GetLocalWallpaper(chatID, userID int) (*domain.ChatWallpaper, error)
	GetSharedWallpapers(chatIDs []int) (map[int]*domain.ChatWallpaper, error)
	GetLocalWallpapers(userID int, chatIDs []int) (map[int]*domain.ChatWallpaper, error)
	SetSharedWallpaper(chatID, uploaderID int, uploadID int64, payload string, updatedAt time.Time) (*domain.ChatWallpaper, *domain.MediaUploadRef, error)
	SetLocalWallpaper(chatID, userID int, uploadID int64, payload string, updatedAt time.Time) (*domain.ChatWallpaper, *domain.MediaUploadRef, error)
	DeleteSharedWallpaper(chatID int) (*domain.MediaUploadRef, error)
	DeleteLocalWallpaper(chatID, userID int) (*domain.MediaUploadRef, error)
}

type MediaUploads interface {
	ValidateUpload(ctx context.Context, userID int, uploadID int64) error
	DeleteUploads(ctx context.Context, refs []domain.MediaUploadRef)
}

type MessageRepo interface {
	GetChatReadInfo(chatID, userID int) (*domain.ChatReadInfo, error)
	GetChatReadInfos(chatIDs, userIDs []int) (map[[2]int]*domain.ChatReadInfo, error)
	GetChatReadStates(chatIDs, userIDs []int) (map[[2]int]*domain.ChatReadInfo, error)
	GetByID(id, userID int) (*domain.Message, error)
	GetByIDs(ids []int, userID int) (map[int]*domain.Message, error)
}

type ChatMuteRepo interface {
	Upsert(chatID, userID int) (*domain.ChatMuteState, error)
	Delete(chatID, userID int) error
	GetChatMuteInfo(chatID, userID int) (*domain.ChatMuteInfo, error)
	GetMutedChatIDs(userID int, chatIDs []int) (map[int]bool, error)
	GetMutedUserIDs(chatID int, userIDs []int) ([]int, error)
}

type ChatPinRepo interface {
	Upsert(chatID, userID int) (*domain.ChatPinState, error)
	Delete(chatID, userID int) error
	GetChatPinInfo(chatID, userID int) (*domain.ChatPinInfo, error)
	GetPinnedChatIDs(userID int, chatIDs []int) (map[int]bool, error)
}

type BlockRepo interface {
	IsBlockedBetween(userA, userB int) (bool, error)
	GetBlockInfo(viewerID, targetID int) (*domain.UserBlockInfo, error)
	GetBlockInfos(viewerID int, targetIDs []int) (map[int]*domain.UserBlockInfo, error)
	GetBlockedIDs(userA int, targetIDs []int) (map[int]bool, error)
}
