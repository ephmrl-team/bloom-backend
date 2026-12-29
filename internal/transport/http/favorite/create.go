package favorite

import (
	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/gofiber/fiber/v2"
)

func (h *FavoriteHandler) Create(c *fiber.Ctx) error {
	userVal := c.Locals("session_user")
	user, ok := userVal.(*domain.User)
	if !ok {
		return fiber.ErrUnauthorized
	}

	var req struct {
		ID                   string `json:"id"`
		SourceMessageID      int    `json:"source_message_id"`
		SourceChatID         int    `json:"source_chat_id"`
		Version              string `json:"version"`
		MessageCiphertext    string `json:"message_ciphertext"`
		MessageNonce         string `json:"message_nonce"`
		MessageSalt          string `json:"message_salt"`
		MessageKeyCiphertext string `json:"message_key_ciphertext"`
		MessageKeyNonce      string `json:"message_key_nonce"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "invalid_request",
			"message": "invalid request",
		})
	}

	favorite, err := h.favoriteApp.Create(c.Context(), user.ID, &domain.Favorite{
		ID:                   req.ID,
		SourceMessageID:      req.SourceMessageID,
		SourceChatID:         req.SourceChatID,
		Version:              req.Version,
		MessageCiphertext:    req.MessageCiphertext,
		MessageNonce:         req.MessageNonce,
		MessageSalt:          req.MessageSalt,
		MessageKeyCiphertext: req.MessageKeyCiphertext,
		MessageKeyNonce:      req.MessageKeyNonce,
	})
	if err != nil {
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
	return c.JSON(favorite)
}
