package media

import (
	"strconv"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/gofiber/fiber/v2"
)

func (h *MediaHandler) DeleteFile(c *fiber.Ctx) error {
	sessionVal := c.Locals("session")
	session, ok := sessionVal.(*domain.Session)
	if !ok {
		return fiber.ErrUnauthorized
	}

	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || id <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "invalid_params",
			"message": "invalid request params",
		})
	}

	if err := h.mediaApp.DeleteFile(c.UserContext(), session.UserID, id); err != nil {
		return writeAppError(c, err)
	}

	return c.SendStatus(fiber.StatusNoContent)
}
