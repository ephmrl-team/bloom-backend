package user

import (
	"errors"
	"strings"

	"github.com/ephmrl-team/bloom-backend/internal/bunny/objectstorage"
	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/upload"
)

func (u *UserApp) PresignAvatar(
	userID int,
	req *domain.PresignAvatarRequest,
) (*objectstorage.PresignedUpload, error) {
	contentType := strings.ToLower(strings.TrimSpace(req.ContentType))
	if contentType == "image/jpg" {
		contentType = "image/jpeg"
	}

	if _, ok := domain.ImageExtension(contentType); !ok {
		return nil, domain.InvalidData("invalid avatar format")
	}

	if err := u.uploads.CanPresign(userID); err != nil {
		switch {
		case errors.Is(err, upload.ErrTooManyPending):
			return nil, domain.TooManyRequests("too many pending avatar uploads")
		case errors.Is(err, upload.ErrTooManyRequests):
			return nil, domain.TooManyRequests("too many avatar uploads, try again later")
		case errors.Is(err, upload.ErrDailyLimit):
			return nil, domain.TooManyRequests("daily avatar upload limit reached")
		default:
			return nil, domain.Failed("failed to check upload limits")
		}
	}

	key := objectstorage.NewUploadKey(userID)

	uploadResult, err := u.storage.PresignUpload(key, contentType, u.avatar.MaxUploadSize, u.avatar.UploadTTL())
	if err != nil {
		return nil, domain.Failed("failed to create upload link")
	}

	u.uploads.Add(key, userID, contentType)

	return uploadResult, nil
}
