package auth

import (
	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/crypto"
	"github.com/gofiber/fiber/v2"
)

func (h *AuthHandler) RecoveryKeyRotate(c *fiber.Ctx) error {
	sessionVal := c.Locals("session")
	session, ok := sessionVal.(*domain.Session)
	if !ok {
		return fiber.ErrUnauthorized
	}

	var req domain.RecoveryKeyRotationRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "invalid_request",
			"message": "invalid request body format",
		})
	}

	if req.Challenge == "" || req.OldAuthLookupID == "" || req.NewAuthLookupID == "" || len(req.Proof) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "invalid_request",
			"message": "missing required recovery key rotation fields",
		})
	}

	if len(req.OldAuthLookupID) < 16 || len(req.OldAuthLookupID) > 22 ||
		len(req.NewAuthLookupID) < 16 || len(req.NewAuthLookupID) > 22 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "invalid_request",
			"message": "invalid auth lookup ID",
		})
	}

	if len(req.Proof) != crypto.SignatureSize {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "invalid_request",
			"message": "invalid proof length",
		})
	}

	masterKey := req.EncryptedMasterKey
	if len(masterKey.Version) == 0 || len(masterKey.Ciphertext) == 0 || len(masterKey.Nonce) == 0 || len(masterKey.Salt) == 0 || len(masterKey.Signature) == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "invalid_request",
			"message": "missing required encrypted master key fields",
		})
	}

	if err := crypto.ValidateVersionBytes(masterKey.Version); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "unsupported_protocol_version",
			"message": "unsupported master key protocol version",
		})
	}

	deletedSessionIDs, err := h.authApp.RecoveryKeyRotate(session.UserID, session.ID, &req)
	if err != nil {
		if appErr, ok := err.(*domain.AppError); ok {
			return c.Status(appErr.Status).JSON(fiber.Map{
				"error":   appErr.Code,
				"message": appErr.Msg,
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "internal_error",
			"message": "failed to rotate recovery key",
		})
	}

	if h.wsHub != nil {
		for _, sessionID := range deletedSessionIDs {
			h.wsHub.DisconnectSession(sessionID)
		}
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"success": true,
	})
}
