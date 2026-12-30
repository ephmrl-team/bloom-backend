package user

import (
	"context"

	"github.com/ephmrl-team/bloom-backend/internal/bunny/objectstorage"
	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

type UserApp interface {
	GetUserByID(id int) (*domain.User, error)
	GetUserByPublicID(id string) (*domain.User, error)
	GetUserByUsername(username string) (*domain.User, error)
	SearchUsersByUsername(username string, limit, offset int) ([]*domain.User, error)
	EditUser(user_id int, editedUser *domain.User) (*domain.User, error)
	DeleteAccount(ctx context.Context, userID int, publicID string) ([]int, []int, error)
	PresignAvatar(userID int, req *domain.PresignAvatarRequest) (*objectstorage.PresignedUpload, error)
	ConfirmAvatar(userID int, req *domain.ConfirmAvatarRequest) (*domain.User, error)
	DeleteAvatar(userID int) (*domain.User, error)
	GetWallpaper(ctx context.Context, userID int) (*domain.ChatWallpaperEvent, error)
	SetWallpaper(ctx context.Context, userID int, payload string, uploadID int64) (*domain.ChatWallpaperEvent, error)
	DeleteWallpaper(ctx context.Context, userID int) (*domain.ChatWallpaperEvent, error)
}

type BlockApp interface {
	BlockUser(ctx context.Context, blockerID int, targetPublicID string) (*domain.UserBlockState, int, error)
	UnblockUser(ctx context.Context, blockerID int, targetPublicID string) (*domain.UserBlockState, int, error)
	GetBlockedUsers(blockerID int) ([]domain.User, error)
}

type ChatApp interface {
	GetChatsByUserID(userID int) ([]*domain.ChatWithLastMessage, error)
}
