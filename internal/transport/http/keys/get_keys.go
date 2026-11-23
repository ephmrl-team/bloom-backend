package keys

import (
	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/gofiber/fiber/v2"
)

func (h *KeysHandler) GetUserKeys(c *fiber.Ctx) error {
	sessionVal := c.Locals("session")
	session, ok := sessionVal.(*domain.Session)
	if !ok {
		return fiber.ErrUnauthorized
	}

	keys_type := c.Params("type")
	if !(keys_type == "master" || keys_type == "bundle") {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "invalid_request",
			"message": "wrong type",
		})
	}

	keys, err := h.keysApp.GetUserKeys(session.UserID, keys_type)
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
	if keys == nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"error":   "not_found",
			"message": "keys not found",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"user_id":    session.PublicID,
		"version":    keys.Version,
		"ciphertext": keys.Ciphertext,
		"nonce":      keys.Nonce,
		"salt":       keys.Salt,
		"signature":  keys.Signature,
	})
}
