package media

import (
	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/gofiber/fiber/v2"
)

func (h *MediaHandler) Quota(c *fiber.Ctx) error {
	sessionVal := c.Locals("session")
	session, ok := sessionVal.(*domain.Session)
	if !ok {
		return fiber.ErrUnauthorized
	}

	quota, err := h.mediaApp.Quota(c.UserContext(), session.UserID)
	if err != nil {
		return writeAppError(c, err)
	}

	return c.JSON(quota)
}
