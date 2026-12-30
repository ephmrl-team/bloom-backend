package media

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

type MediaRepo interface {
	Reserve(ctx context.Context, p *domain.MediaReserveParams) (*domain.MediaReserveResult, error)
	GetUpload(ctx context.Context, userID int, contentKey string) (*domain.MediaUploadRecord, error)
	GetUploadByID(ctx context.Context, userID int, uploadID int64) (*domain.MediaUploadRecord, error)
	ExpireUpload(ctx context.Context, uploadID int64) error
	Confirm(ctx context.Context, p *domain.MediaConfirmParams, copyFn func() error) (*domain.MediaConfirmResult, error)
	ListExpired(ctx context.Context, now time.Time, limit int) ([]domain.MediaExpiredUpload, error)
	ExpireByID(ctx context.Context, id int64, now time.Time) (string, error)
	GetQuota(ctx context.Context, userID int, now time.Time) (*domain.MediaQuotaSnapshot, error)
	ListFiles(ctx context.Context, userID int, beforeID int64, limit int) ([]domain.MediaFileRecord, error)
	StartDelete(ctx context.Context, userID int, uploadID int64) (*domain.MediaDeleteState, error)
	FinalizeDelete(ctx context.Context, userID int, uploadID int64, now time.Time) error
	ListDeleting(ctx context.Context, afterID int64, limit int) ([]domain.MediaDeletingUpload, error)
}
