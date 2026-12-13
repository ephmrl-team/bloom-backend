package report

import (
	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/gofiber/fiber/v2"
)

func (h *ReportHandler) Create(c *fiber.Ctx) error {
	sessionVal := c.Locals("session")
	session, ok := sessionVal.(*domain.Session)
	if !ok {
		return fiber.ErrUnauthorized
	}

	var req struct {
		UserID    string  `json:"user_id"`
		ChatID    *int    `json:"chat_id"`
		MessageID *int    `json:"message_id"`
		Reason    string  `json:"reason"`
		Details   *string `json:"details"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "invalid_request",
			"message": "invalid request",
		})
	}

	if err := h.reportApp.CreateReport(
		c.Context(),
		session.UserID,
		req.UserID,
		req.ChatID,
		req.MessageID,
		req.Reason,
		req.Details,
	); err != nil {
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

	return c.JSON(fiber.Map{"success": true})
}
