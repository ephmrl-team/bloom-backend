package user

import (
	"strings"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/gofiber/fiber/v2"
)

func (h *UserHandler) SearchByUsername(c *fiber.Ctx) error {
	query := strings.TrimSpace(c.Query("q", ""))
	limit := c.QueryInt("limit", 20)
	offset := c.QueryInt("offset", 0)

	if limit < 1 {
		limit = 20
	} else if limit > 20 {
		limit = 20
	}

	if offset < 0 {
		offset = 0
	}

	if len(query) < 3 {
		return c.JSON([]*domain.User{})
	}

	users, err := h.userApp.SearchUsersByUsername(query, limit, offset)
	if appErr, ok := err.(*domain.AppError); ok {
		return c.Status(appErr.Status).JSON(fiber.Map{
			"error":   appErr.Code,
			"message": appErr.Msg,
		})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "internal_error",
			"message": "internal error",
		})
	}

	return c.JSON(users)
}
