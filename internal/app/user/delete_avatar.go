package user

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/ephmrl-team/bloom-backend/internal/bunny/objectstorage"
	"github.com/ephmrl-team/bloom-backend/internal/domain"
)

func (u *UserApp) DeleteAvatar(userID int) (*domain.User, error) {
	unlockUser := u.locks.Lock(fmt.Sprintf("user/%d", userID))
	defer unlockUser()

	currentUser, err := u.users.GetByID(userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.NotFound("user not found")
		}

		return nil, domain.Failed("failed to get user")
	}

	if currentUser.Avatar == nil || *currentUser.Avatar == "" {
		if currentUser.AvatarThumbhash == nil {
			return currentUser, nil
		}

		updatedUser, err := u.users.ClearAvatar(currentUser.ID)
		if err != nil {
			return nil, domain.Failed("failed to delete avatar")
		}

		return updatedUser, nil
	}

	oldFilename := *currentUser.Avatar
	oldKey := objectstorage.AvatarKey(oldFilename)

	unlockAvatar := u.locks.Lock(oldKey)
	defer unlockAvatar()

	updatedUser, err := u.users.ClearAvatar(currentUser.ID)
	if err != nil {
		return nil, domain.Failed("failed to delete avatar")
	}

	count, err := u.users.CountByAvatar(oldFilename)
	if err == nil && count == 0 {
		_ = u.storage.Delete(oldKey)
	}

	return updatedUser, nil
}
