package user

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

type PresenceCleaner interface {
	Delete(userID int) error
}

type MediaUploads interface {
	ValidateUpload(ctx context.Context, userID int, uploadID int64) error
	DeleteUploads(ctx context.Context, refs []domain.MediaUploadRef)
}

type UserRepo interface {
	GetByID(id int) (*domain.User, error)
	GetByUsername(username string) (*domain.User, error)
	GetAllUsers(limit, offset int) ([]*domain.User, error)
	Edit(user *domain.User) error
	SearchUsersByUsername(query string, limit, offset int) ([]*domain.User, error)
	GetByPublicID(id string) (*domain.User, error)
	GetUsersByPublicIDs(ids []string) ([]domain.User, error)
	GetUsersByIDs(ids []int) ([]domain.User, error)
	DeleteAccount(ctx context.Context, userID int) ([]int, []int, []domain.MediaUploadRef, error)
	UpdateAvatar(id int, filename string, thumbhash *string) (*domain.User, error)
	ClearAvatar(id int) (*domain.User, error)
	CountByAvatar(filename string) (int, error)
	GetWallpaper(userID int) (*domain.ChatWallpaper, error)
	SetWallpaper(userID int, uploadID int64, payload string, updatedAt time.Time) (*domain.ChatWallpaper, *domain.MediaUploadRef, error)
	DeleteWallpaper(userID int) (*domain.MediaUploadRef, error)
}
