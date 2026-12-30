package chat

import (
	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/transport/ws/events"
	"github.com/gofiber/fiber/v2"
)

func (h *ChatHandler) SetWallpaper(c *fiber.Ctx) error {
	sessionVal := c.Locals("session")
	session, ok := sessionVal.(*domain.Session)
	if !ok {
		return fiber.ErrUnauthorized
	}

	chatID, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "invalid_params",
			"message": "invalid request params",
		})
	}

	var req struct {
		Scope    string `json:"scope"`
		Payload  string `json:"payload"`
		UploadID int64  `json:"upload_id"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "invalid_request",
			"message": "invalid request",
		})
	}

	event, recipientIDs, err := h.chatApp.SetChatWallpaper(c.Context(), session.UserID, chatID, req.Scope, req.Payload, req.UploadID)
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

	for _, recipientID := range recipientIDs {
		events.SendChatWallpaper(h.wsHub, recipientID, event)
	}

	return c.JSON(event)
}
