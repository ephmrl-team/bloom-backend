package user

import (
	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/transport/ws/events"
	"github.com/gofiber/fiber/v2"
)

func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	sessionVal := c.Locals("session")
	session, ok := sessionVal.(*domain.Session)
	if !ok {
		return fiber.ErrUnauthorized
	}

	deletedChatIDs, affectedPeerIDs, err := h.userApp.DeleteAccount(c.Context(), session.UserID, session.PublicID)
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

	h.wsHub.DisconnectUser(session.UserID)

	for i, chatID := range deletedChatIDs {
		if i >= len(affectedPeerIDs) {
			break
		}
		peerID := affectedPeerIDs[i]
		if peerID == 0 {
			continue
		}
		events.SendChatDeleted(h.wsHub, peerID, chatID)
	}

	return c.JSON(fiber.Map{"success": true})
}
