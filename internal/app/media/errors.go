package media

import (
	"errors"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

func mapMediaError(err error, fallback string) error {
	if err == nil {
		return nil
	}

	var appErr *domain.AppError
	if errors.As(err, &appErr) {
		return appErr
	}

	switch {
	case errors.Is(err, domain.ErrMediaDailyQuotaExceeded):
		return domain.DailyQuotaExceeded("daily upload limit reached")
	case errors.Is(err, domain.ErrMediaTotalQuotaExceeded):
		return domain.TotalQuotaExceeded("total storage quota reached")
	case errors.Is(err, domain.ErrMediaTooManyPending):
		return domain.TooManyPendingUploads("too many pending uploads")
	case errors.Is(err, domain.ErrMediaRateLimited):
		return domain.UploadRateLimited("too many upload requests, try again later")
	case errors.Is(err, domain.ErrMediaUploadNotFound):
		return domain.UploadNotFound("upload not found")
	case errors.Is(err, domain.ErrMediaUploadExpired):
		return domain.UploadExpired("upload expired")
	case errors.Is(err, domain.ErrMediaKeyConflict):
		return domain.InvalidData("invalid file key")
	default:
		return domain.Failed(fallback)
	}
}
