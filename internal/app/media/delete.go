package media

import (
	"context"
	"fmt"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/bunny/objectstorage"
	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

func (m *MediaApp) DeleteFile(ctx context.Context, userID int, uploadID int64) error {
	if uploadID <= 0 {
		return domain.InvalidData("invalid file id")
	}

	unlock := m.locks.Lock(fmt.Sprintf("user/%d", userID))
	defer unlock()

	now := time.Now().UTC()
	state, err := m.repo.StartDelete(ctx, userID, uploadID)
	if err != nil {
		return mapMediaError(err, "failed to delete file")
	}

	if state.Status == "deleted" {
		return nil
	}
	if state.Status != "deleting" {
		return domain.UploadNotFound("file not found")
	}

	finalKey := objectstorage.MediaKey(state.UploadKey)
	if err := m.storage.Delete(finalKey); err != nil {
		return domain.Failed("failed to delete file")
	}

	if err := m.repo.FinalizeDelete(ctx, userID, uploadID, now); err != nil {
		return mapMediaError(err, "failed to delete file")
	}

	return nil
}

func (m *MediaApp) ValidateUpload(ctx context.Context, userID int, uploadID int64) error {
	if uploadID <= 0 {
		return domain.InvalidData("invalid upload id")
	}
	upload, err := m.repo.GetUploadByID(ctx, userID, uploadID)
	if err != nil {
		return mapMediaError(err, "failed to get upload")
	}
	if upload.Status != "confirmed" {
		return domain.UploadNotFound("upload not found")
	}
	return nil
}

func (m *MediaApp) DeleteUploads(ctx context.Context, refs []domain.MediaUploadRef) {
	for _, ref := range refs {
		if ref.UploadID <= 0 || ref.UserID <= 0 {
			continue
		}
		if err := m.DeleteFile(ctx, ref.UserID, ref.UploadID); err != nil {
			continue
		}
	}
}
