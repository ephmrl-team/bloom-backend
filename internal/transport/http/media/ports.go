package media

import (
	"context"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

type MediaApp interface {
	Presign(ctx context.Context, userID int, req *domain.PresignMediaRequest) (*domain.PresignMediaResponse, error)
	Confirm(ctx context.Context, userID int, req *domain.ConfirmMediaRequest) (*domain.ConfirmMediaResponse, error)
	Quota(ctx context.Context, userID int) (*domain.MediaQuota, error)
}
