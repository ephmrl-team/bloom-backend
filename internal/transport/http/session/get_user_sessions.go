package session

import (
	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/gofiber/fiber/v2"
)

func (h *SessionHandler) GetUserSessions(c *fiber.Ctx) error {
	sessionVal := c.Locals("session")
	session, ok := sessionVal.(*domain.Session)
	if !ok {
		return fiber.ErrUnauthorized
	}

	sessions, err := h.sessionApp.GetUserSessions(session.UserID)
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

	return c.JSON(sessions)
}
