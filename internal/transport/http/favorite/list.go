package favorite

import (
	"strconv"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/gofiber/fiber/v2"
)

func (h *FavoriteHandler) List(c *fiber.Ctx) error {
	userVal := c.Locals("session_user")
	user, ok := userVal.(*domain.User)
	if !ok {
		return fiber.ErrUnauthorized
	}

	var beforeCreatedAt *time.Time
	beforeID := c.Query("before_id")
	if raw := c.Query("before_created_at"); raw != "" {
		parsed, err := time.Parse(time.RFC3339Nano, raw)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error":   "invalid_request",
				"message": "invalid cursor",
			})
		}
		beforeCreatedAt = &parsed
	}

	limit := 0
	if raw := c.Query("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error":   "invalid_request",
				"message": "invalid limit",
			})
		}
		limit = parsed
	}

	list, err := h.favoriteApp.List(c.Context(), user.ID, beforeCreatedAt, beforeID, limit)
	if err != nil {
		if appErr, ok := err.(*domain.AppError); ok {
			return c.Status(appErr.Status).JSON(fiber.Map{
				"error":   appErr.Code,
				"message": appErr.Msg,
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "internal_error",
			"message": "internal error",
		})
	}
	return c.JSON(list)
}
