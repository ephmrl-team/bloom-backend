package message

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/transport/ws/events"
	"github.com/gofiber/fiber/v2"
)

func (h *MessageHandler) DeleteMessage(c *fiber.Ctx) error {
	sessionVal := c.Locals("session")
	session, ok := sessionVal.(*domain.Session)
	if !ok {
		return fiber.ErrUnauthorized
	}

	messageID, err := c.ParamsInt("id")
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

	deletion, created, chat, err := h.messageApp.DeleteMessage(c.Context(), session.UserID, messageID, forEveryone)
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

	outMsg := struct {
		Type        string    `json:"type"`
		ID          int       `json:"id"`
		ChatID      int       `json:"chat_id"`
		MessageIDs  []int     `json:"message_ids"`
		ForEveryone bool      `json:"for_everyone"`
		DeletedAt   time.Time `json:"deleted_at"`
	}{
		Type:        "message.deleted",
		ID:          deletion.ID,
		ChatID:      deletion.ChatID,
		MessageIDs:  []int{deletion.MessageID},
		ForEveryone: deletion.ForEveryone,
		DeletedAt:   deletion.DeletedAt,
	}

	if created {
		switch {
		case deletion.ForEveryone && chat.Type == "private":
			if other := h.chatApp.GetOtherMember(chat, session.UserID); other != nil {
				events.SendMessageDeleted(h.wsHub, other.ID, deletion)
			}
			events.SendMessageDeleted(h.wsHub, session.UserID, deletion)
		case deletion.ForEveryone && chat.Type == "group":
			members, err := h.chatApp.GetGroupMembers(c.Context(), chat.ID)
			if err == nil {
				for i := range members {
					if members[i].MemberID == session.UserID {
						continue
					}
					events.SendMessageDeleted(h.wsHub, members[i].MemberID, deletion)
				}
			}
			events.SendMessageDeleted(h.wsHub, session.UserID, deletion)
		default:
			events.SendMessageDeleted(h.wsHub, session.UserID, deletion)
		}
	}

	return c.JSON(outMsg)
}
