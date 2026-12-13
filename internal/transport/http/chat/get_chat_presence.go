package chat

import (
	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/gofiber/fiber/v2"
)

func (h *ChatHandler) GetChatPresence(c *fiber.Ctx) error {
	sessionVal := c.Locals("session")
	session, ok := sessionVal.(*domain.Session)
	if !ok {
		return fiber.ErrUnauthorized
	}

	id, err := c.ParamsInt("id")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "invalid_params",
			"message": "invalid request params",
		})
	}

	chat, err := h.chatApp.GetChatByID(c.Context(), session.UserID, id)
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

	if chat.Type != "private" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "invalid_request",
			"message": "presence is not supported for group chats",
		})
	}

	other := h.chatApp.GetOtherMember(chat, session.UserID)
	if other == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "not_found",
			"message": "chat member not found",
		})
	}

	blocked, err := h.chatApp.IsBlockedBetween(session.UserID, other.ID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "internal_error",
			"message": "internal error",
		})
	}
	if blocked {
		return c.JSON(fiber.Map{
			"chat_id":      chat.ID,
			"user_id":      other.PublicID,
			"online":       false,
			"last_seen_at": nil,
		})
	}

	lastSeenAt, err := h.presenceApp.GetLastSeen(other.ID)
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

	return c.JSON(fiber.Map{
		"chat_id":      chat.ID,
		"user_id":      other.PublicID,
		"online":       h.wsHub.IsInChat(other.ID, chat.ID),
		"last_seen_at": lastSeenAt,
	})
}
