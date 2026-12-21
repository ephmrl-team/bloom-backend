package user

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/ephmrl-team/bloom-backend/internal/bunny/objectstorage"
	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

func (u *UserApp) ConfirmAvatar(
	userID int,
	req *domain.ConfirmAvatarRequest,
) (*domain.User, error) {
	key := strings.TrimSpace(req.Key)
	if key == "" || !strings.HasPrefix(key, objectstorage.UploadUserPrefix(userID)) {
		return nil, domain.InvalidData("invalid upload")
	}

	var thumbhash *string
	if req.Thumbhash != nil && strings.TrimSpace(*req.Thumbhash) != "" {
		normalized, ok := domain.NormalizeThumbhash(*req.Thumbhash)
		if !ok {
			return nil, domain.InvalidData("invalid thumbhash")
		}
		thumbhash = &normalized
	}

	pending, ok := u.uploads.Get(userID, key)
	if !ok {
		return nil, domain.InvalidData("invalid upload")
	}

	unlockUser := u.locks.Lock(fmt.Sprintf("user/%d", userID))
	defer unlockUser()

	info, err := u.storage.Stat(key)
	if err != nil {
		if errors.Is(err, objectstorage.ErrNotFound) {
			u.discardUpload(key)

			return nil, domain.InvalidData("upload not found")
		}

		return nil, domain.Failed("failed to check upload")
	}

	if info.Size <= 0 {
		u.discardUpload(key)

		return nil, domain.InvalidData("empty avatar")
	}
	if info.Size > u.avatar.MaxSize {
		u.discardUpload(key)

		return nil, domain.InvalidData("avatar is too large")
	}
	if info.ContentType != pending.ContentType {
		u.discardUpload(key)

		return nil, domain.InvalidData("invalid avatar format")
	}

	data, contentType, err := u.storage.Download(key, u.avatar.MaxSize)
	if err != nil {
		if errors.Is(err, objectstorage.ErrNotFound) {
			u.discardUpload(key)

			return nil, domain.InvalidData("upload not found")
		}
		if errors.Is(err, objectstorage.ErrTooLarge) {
			u.discardUpload(key)

			return nil, domain.InvalidData("avatar is too large")
		}

		return nil, domain.Failed("failed to read upload")
	}

	if len(data) == 0 {
		u.discardUpload(key)

		return nil, domain.InvalidData("empty avatar")
	}

	detectedType := domain.ImageContentType(data)
	extension, ok := domain.ImageExtension(detectedType)
	if !ok || detectedType != pending.ContentType || contentType != detectedType {
		u.discardUpload(key)

		return nil, domain.InvalidData("invalid avatar format")
	}

	filename := objectstorage.ImageFilename(data, extension)
	finalKey := objectstorage.AvatarKey(filename)

	unlockFinal := u.locks.Lock(finalKey)
	finalLocked := true
	defer func() {
		if finalLocked {
			unlockFinal()
		}
	}()

	exists, err := u.storage.Exists(finalKey)
	if err != nil {
		return nil, domain.Failed("failed to check avatar")
	}

	if !exists {
		if err := u.storage.Copy(key, finalKey, detectedType); err != nil {
			return nil, domain.Failed("failed to save avatar")
		}
	}

	currentUser, err := u.users.GetByID(userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.NotFound("user not found")
		}

		return nil, domain.Failed("failed to get user")
	}

	if currentUser.Avatar != nil && *currentUser.Avatar == filename {
		sameThumbhash := currentUser.AvatarThumbhash == nil && thumbhash == nil ||
			currentUser.AvatarThumbhash != nil && thumbhash != nil && *currentUser.AvatarThumbhash == *thumbhash
		if req.Thumbhash == nil || sameThumbhash {
			u.discardUpload(key)

			return currentUser, nil
		}
	}

	updatedUser, err := u.users.UpdateAvatar(currentUser.ID, filename, thumbhash)
	if err != nil {
		return nil, domain.Failed("failed to update avatar")
	}

	unlockFinal()
	finalLocked = false

	if currentUser.Avatar != nil {
		oldFilename := *currentUser.Avatar
		if oldFilename != "" && oldFilename != filename {
			func() {
				unlockOld := u.locks.Lock(objectstorage.AvatarKey(oldFilename))
				defer unlockOld()

				count, err := u.users.CountByAvatar(oldFilename)
				if err == nil && count == 0 {
					_ = u.storage.Delete(objectstorage.AvatarKey(oldFilename))
				}
			}()
		}
	}

	u.discardUpload(key)

	return updatedUser, nil
}

func (u *UserApp) discardUpload(key string) {
	_ = u.storage.Delete(key)
	u.uploads.Remove(key)
}
