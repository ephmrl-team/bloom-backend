package auth

import (
	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/gofiber/fiber/v2"
)

func (h *AuthHandler) RecoveryKeyRotateBegin(c *fiber.Ctx) error {
	sessionVal := c.Locals("session")
	session, ok := sessionVal.(*domain.Session)
	if !ok {
		return fiber.ErrUnauthorized
	}

	challenge, err := h.authApp.RecoveryKeyRotateBegin(session.UserID)
	if err != nil {
		if appErr, ok := err.(*domain.AppError); ok {
			return c.Status(appErr.Status).JSON(fiber.Map{
				"error":   appErr.Code,
				"message": appErr.Msg,
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "internal_error",
			"message": "failed to begin recovery key rotation",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"challenge": challenge,
	})
}
