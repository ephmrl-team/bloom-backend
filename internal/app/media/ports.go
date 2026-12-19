package media

import (
	"context"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

type MediaRepo interface {
	Reserve(ctx context.Context, p *domain.MediaReserveParams) (*domain.MediaReserveResult, error)
	GetUpload(ctx context.Context, userID int, contentKey string) (*domain.MediaUploadRecord, error)
	GetBlobSize(ctx context.Context, contentKey string) (int64, bool, error)
	ExpireUpload(ctx context.Context, uploadID int64) error
	Confirm(ctx context.Context, p *domain.MediaConfirmParams, copyFn func() error) (*domain.MediaConfirmResult, error)
	ListExpired(ctx context.Context, now time.Time, limit int) ([]domain.MediaExpiredUpload, error)
	ExpireByID(ctx context.Context, id int64, now time.Time) (string, error)
	GetQuota(ctx context.Context, userID int, now time.Time) (*domain.MediaQuotaSnapshot, error)
}
