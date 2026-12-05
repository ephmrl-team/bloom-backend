package push

import (
	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/gofiber/fiber/v2"
)

func (h *PushHandler) Register(c *fiber.Ctx) error {
	sessionUser, ok := c.Locals("session_user").(*domain.User)
	if !ok {
		return fiber.ErrUnauthorized
	}

	var req domain.RegisterPushTokenRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "invalid_request",
			"message": "invalid request",
		})
	}

	session, ok := c.Locals("session").(*domain.Session)
	if !ok {
		return fiber.ErrUnauthorized
	}

	if err := h.pushApp.Register(c.Context(), sessionUser.ID, session.ID, &req); err != nil {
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

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
	})
}
