package media

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/bunny/objectstorage"
	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

func (m *MediaApp) Presign(
	ctx context.Context,
	userID int,
	req *domain.PresignMediaRequest,
) (*domain.PresignMediaResponse, error) {
	contentKey := strings.TrimSpace(req.Key)
	if !objectstorage.ValidMediaContentKey(contentKey) {
		return nil, domain.InvalidData("invalid file key")
	}
	if req.Size <= 0 {
		return nil, domain.InvalidData("invalid file size")
	}
	if req.Size > m.cfg.MaxBlobSize {
		return nil, domain.FileTooLarge("file is too large")
	}

	unlock := m.locks.Lock(fmt.Sprintf("user/%d", userID))
	defer unlock()

	now := time.Now().UTC()
	uploadKey := objectstorage.NewUploadKey(userID)
	reserved, err := m.repo.Reserve(ctx, &domain.MediaReserveParams{
		UserID:         userID,
		ContentKey:     contentKey,
		UploadKey:      uploadKey,
		Size:           req.Size,
		Now:            now,
		ExpiresAt:      now.Add(m.cfg.UploadTTL()),
		TotalLimit:     m.cfg.TotalLimit,
		MaxPending:     m.cfg.MaxPending,
		PresignPerHour: m.cfg.PresignPerHour,
	})
	if err != nil {
		return nil, mapMediaError(err, "failed to reserve upload")
	}

	uploadTTL := m.cfg.UploadTTL()
	urlTTL := uploadTTL - time.Minute
	if urlTTL <= 0 {
		urlTTL = uploadTTL
	}

	presigned, err := m.storage.PresignUpload(
		reserved.UploadKey,
		mediaContentType,
		m.cfg.MaxBlobSize,
		urlTTL,
	)
	if err != nil {
		_ = m.repo.ExpireUpload(ctx, reserved.ID)

		return nil, domain.Failed("failed to create upload link")
	}

	finalKey := objectstorage.MediaKey(reserved.UploadKey)

	return &domain.PresignMediaResponse{
		Key:     contentKey,
		FileURL: m.storage.PublicURL(finalKey),
		Size:    reserved.Size,
		Upload: &domain.MediaUpload{
			URL:       presigned.URL,
			Method:    presigned.Method,
			Headers:   presigned.Headers,
			ExpiresAt: presigned.ExpiresAt.UTC(),
		},
	}, nil
}
