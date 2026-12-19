package media

import (
	"strconv"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/gofiber/fiber/v2"
)

func (h *MediaHandler) ListFiles(c *fiber.Ctx) error {
	sessionVal := c.Locals("session")
	session, ok := sessionVal.(*domain.Session)
	if !ok {
		return fiber.ErrUnauthorized
	}

	var beforeID int64
	if raw := c.Query("before_id"); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || parsed <= 0 {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error":   "invalid_params",
				"message": "invalid request params",
			})
		}
		beforeID = parsed
	}

	limit := c.QueryInt("limit", 0)
	files, err := h.mediaApp.ListFiles(c.UserContext(), session.UserID, beforeID, limit)
	if err != nil {
		return writeAppError(c, err)
	}

	return c.JSON(files)
}
