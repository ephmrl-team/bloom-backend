package chat

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/transport/ws/events"
	"github.com/gofiber/fiber/v2"
)

func (h *ChatHandler) DeleteChat(c *fiber.Ctx) error {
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
		Scope string `json:"scope"`
	}
	if len(c.Body()) > 0 {
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error":   "invalid_request",
				"message": "invalid request",
			})
		}
	}

	if req.Scope == "" {
		req.Scope = "me"
	}
	if req.Scope != "me" && req.Scope != "everyone" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "invalid_request",
			"message": "invalid request",
		})
	}

	forEveryone := req.Scope == "everyone"

	deletion, _, recipientIDs, err := h.chatApp.DeleteChat(c.Context(), session.UserID, chatID, forEveryone)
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

	if deletion.ForEveryone {
		for _, recipientID := range recipientIDs {
			events.SendChatDeleted(h.wsHub, recipientID, deletion.ChatID)
		}
	}
	events.SendChatDeleted(h.wsHub, session.UserID, deletion.ChatID)

	outMsg := struct {
		Type        string    `json:"type"`
		ChatID      int       `json:"chat_id"`
		ForEveryone bool      `json:"for_everyone"`
		DeletedAt   time.Time `json:"deleted_at"`
	}{
		Type:        "chat.deleted",
		ChatID:      deletion.ChatID,
		ForEveryone: deletion.ForEveryone,
		DeletedAt:   deletion.DeletedAt,
	}

	return c.JSON(outMsg)
}
