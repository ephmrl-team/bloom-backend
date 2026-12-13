package user

import (
	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/transport/ws/events"
	"github.com/gofiber/fiber/v2"
)

func (h *UserHandler) BlockUser(c *fiber.Ctx) error {
	sessionVal := c.Locals("session")
	session, ok := sessionVal.(*domain.Session)
	if !ok {
		return fiber.ErrUnauthorized
	}

	state, targetID, err := h.blockApp.BlockUser(c.Context(), session.UserID, c.Params("id"))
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

	events.SendUserBlock(h.wsHub, session.UserID, state.UserID, state.IsBlocked)
	h.notifyBlockPresence(session, targetID, state.UserID)

	return c.JSON(state)
}

func (h *UserHandler) notifyBlockPresence(session *domain.Session, targetID int, targetPublicID string) {
	chats, err := h.chatApp.GetChatsByUserID(session.UserID)
	if err != nil {
		return
	}
	for _, chat := range chats {
		if chat.Type != "private" {
			continue
		}
		for _, member := range chat.Members {
			if member.ID == targetID {
				events.SendPresence(h.wsHub, targetID, chat.ID, session.PublicID, false, nil)
				events.SendPresence(h.wsHub, session.UserID, chat.ID, targetPublicID, false, nil)
				return
			}
		}
	}
}
