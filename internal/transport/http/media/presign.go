package media

import (
	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/gofiber/fiber/v2"
)

func (h *MediaHandler) Presign(c *fiber.Ctx) error {
	sessionVal := c.Locals("session")
	session, ok := sessionVal.(*domain.Session)
	if !ok {
		return fiber.ErrUnauthorized
	}

	var req domain.PresignMediaRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "invalid_request",
			"message": "invalid request",
		})
	}

	resp, err := h.mediaApp.Presign(c.UserContext(), session.UserID, &req)
	if err != nil {
		return writeAppError(c, err)
	}

	return c.JSON(resp)
}
