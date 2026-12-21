package user

import (
	"database/sql"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/ephmrl-team/bloom-backend/internal/config"
	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
)

func (u *UserApp) EditUser(user_id int, editedUser *domain.User) (*domain.User, error) {
	user, err := u.users.GetByID(user_id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.NotFound("user not found")
		}
		logger.LogError(err.Error(), "user-app")
		return nil, domain.Failed("failed to get user")
	}

	if user == nil {
		return nil, domain.NotFound("user not found")
	}

	if editedUser.Username == "" {
		user.Username = ""
	} else if editedUser.Username != user.Username {
		if !config.UsernameRegex.MatchString(editedUser.Username) {
			return nil, domain.InvalidData("invalid username")
		}

		usernameLen := utf8.RuneCountInString(editedUser.Username)
		if usernameLen < 3 || usernameLen > 30 {
			return nil, domain.InvalidData("invalid username")
		}

		if strings.Contains(editedUser.Username, "--") {
			return nil, domain.InvalidData("invalid username")
		}

		if editedUser.Username != strings.ToLower(editedUser.Username) {
			return nil, domain.InvalidData("invalid username")
		}

		if domain.IsReservedUsername(editedUser.Username) {
			return nil, domain.InvalidData("username is reserved")
		}

		existing, err := u.users.GetByUsername(editedUser.Username)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			logger.LogError(err.Error(), "user-app")
			return nil, domain.Failed("failed to check username")
		}

		if existing != nil && existing.ID != editedUser.ID {
			return nil, domain.AlreadyExists("user with this username already exists")
		}

		user.Username = editedUser.Username
	}

	if editedUser.DisplayName != nil {
		dLen := utf8.RuneCountInString(*editedUser.DisplayName)
		if dLen > 20 {
			return nil, domain.InvalidData("invalid length of display name")
		}
		if dLen == 0 {
			user.DisplayName = nil
		} else {
			user.DisplayName = editedUser.DisplayName
		}
	}

	if editedUser.Description != nil {
		if utf8.RuneCountInString(*editedUser.Description) <= 150 {
			user.Description = editedUser.Description
		} else {
			return nil, domain.InvalidData("invalid length of description")
		}
	}

	editUserErr := u.users.Edit(user)
	if editUserErr != nil {
		logger.LogError(editUserErr.Error(), "user-app")
		return nil, domain.Failed("failed to edit user")
	}

	return user, nil
}
