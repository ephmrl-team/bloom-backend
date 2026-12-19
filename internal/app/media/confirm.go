package media

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/bunny/objectstorage"
	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

func (m *MediaApp) Confirm(
	ctx context.Context,
	userID int,
	req *domain.ConfirmMediaRequest,
) (*domain.ConfirmMediaResponse, error) {
	contentKey := strings.TrimSpace(req.Key)
	if !objectstorage.ValidMediaContentKey(contentKey) {
		return nil, domain.InvalidData("invalid file key")
	}

	unlock := m.locks.Lock(fmt.Sprintf("user/%d", userID))
	defer unlock()

	now := time.Now().UTC()
	upload, err := m.repo.GetUpload(ctx, userID, contentKey)
	if err != nil {
		return nil, mapMediaError(err, "failed to get upload")
	}

	finalKey := objectstorage.MediaKey(contentKey)
	fileURL := m.storage.PublicURL(finalKey)

	switch upload.Status {
	case "confirmed":
		return &domain.ConfirmMediaResponse{
			Key:          contentKey,
			FileURL:      fileURL,
			Size:         upload.ActualSize,
			ChargedBytes: upload.ChargedBytes,
		}, nil
	case "expired":
		return nil, domain.UploadExpired("upload expired")
	case "pending":
	default:
		return nil, domain.UploadNotFound("upload not found")
	}

	if !upload.ExpiresAt.After(now) {
		_ = m.repo.ExpireUpload(ctx, upload.ID)
		_ = m.storage.Delete(upload.UploadKey)

		return nil, domain.UploadExpired("upload expired")
	}

	info, err := m.storage.Stat(upload.UploadKey)
	if err != nil {
		if errors.Is(err, objectstorage.ErrNotFound) {
			_ = m.repo.ExpireUpload(ctx, upload.ID)

			return nil, domain.UploadNotFound("upload not found")
		}

		return nil, domain.Failed("failed to check upload")
	}

	if info.Size <= 0 {
		_ = m.repo.ExpireUpload(ctx, upload.ID)
		_ = m.storage.Delete(upload.UploadKey)

		return nil, domain.InvalidData("empty file")
	}
	if info.Size > m.cfg.MaxBlobSize {
		_ = m.repo.ExpireUpload(ctx, upload.ID)
		_ = m.storage.Delete(upload.UploadKey)

		return nil, domain.FileTooLarge("file is too large")
	}

	copyFn := func() error {
		return m.storage.Copy(upload.UploadKey, finalKey, mediaContentType)
	}

	result, err := m.repo.Confirm(ctx, &domain.MediaConfirmParams{
		UserID:     userID,
		UploadID:   upload.ID,
		ContentKey: contentKey,
		ActualSize: info.Size,
		Now:        now,
		TotalLimit: m.cfg.TotalLimit,
		DailyLimit: m.cfg.DailyLimit,
	}, copyFn)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrMediaUploadExpired):
			_ = m.storage.Delete(upload.UploadKey)

			return nil, domain.UploadExpired("upload expired")
		case errors.Is(err, domain.ErrMediaKeyConflict):
			_ = m.repo.ExpireUpload(ctx, upload.ID)
			_ = m.storage.Delete(upload.UploadKey)

			return nil, domain.InvalidData("invalid file key")
		case errors.Is(err, domain.ErrMediaDailyQuotaExceeded), errors.Is(err, domain.ErrMediaTotalQuotaExceeded):
			_ = m.repo.ExpireUpload(ctx, upload.ID)
			_ = m.storage.Delete(upload.UploadKey)

			return nil, mapMediaError(err, "failed to confirm upload")
		default:
			return nil, mapMediaError(err, "failed to confirm upload")
		}
	}

	_ = m.storage.Delete(upload.UploadKey)

	return &domain.ConfirmMediaResponse{
		Key:          contentKey,
		FileURL:      fileURL,
		Size:         result.ActualSize,
		ChargedBytes: result.ChargedBytes,
	}, nil
}
