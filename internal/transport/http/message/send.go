package message

import (
	"context"
	"encoding/json"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/crypto"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/crypto/validations"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/logger"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func (h *MessageHandler) Send(c *fiber.Ctx) error {
	userVal := c.Locals("session_user")
	sessionUser, ok := userVal.(*domain.User)
	if !ok {
		return fiber.ErrUnauthorized
	}

	var req struct {
		Version         string `json:"version"`
		Ciphertext      string `json:"ciphertext"`
		Nonce           string `json:"nonce"`
		Salt            string `json:"salt"`
		ChatID          int    `json:"chat_id"`
		ReplyTo         int    `json:"reply_to"`
		ClientMessageID string `json:"client_message_id"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "invalid_request",
			"message": "invalid request",
		})
	}

	if req.Ciphertext == "" || req.Nonce == "" || req.Salt == "" || req.ChatID == 0 {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "invalid_request",
			"message": "invalid request",
		})
	}

	if err := crypto.ValidateVersion(req.Version); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "unsupported_protocol_version",
			"message": "unsupported protocol version",
		})
	}

	if err := validations.ValidateCryptoLength(req.Nonce, crypto.NonceSize); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "invalid_nonce_length",
			"message": "invalid nonce length",
		})
	}

	if err := validations.ValidateCryptoLength(req.Salt, crypto.SaltSize); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "invalid_salt_length",
			"message": "invalid salt length",
		})
	}

	if req.ClientMessageID != "" {
		if _, err := uuid.Parse(req.ClientMessageID); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error":   "invalid_client_message_id",
				"message": "invalid client message id",
			})
		}
	}

	message, chat, replayed, err := h.messageApp.Send(c.Context(), sessionUser.ID, &domain.SocketMessage{
		Version:         req.Version,
		Ciphertext:      req.Ciphertext,
		Nonce:           req.Nonce,
		Salt:            req.Salt,
		ChatID:          req.ChatID,
		ReplyTo:         req.ReplyTo,
		ClientMessageID: req.ClientMessageID,
	})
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

	if replayed {
		return c.JSON(message)
	}

	outMsg := struct {
		Type    string          `json:"type"`
		ID      int             `json:"id"`
		UserID  string          `json:"user_id"`
		ReplyTo *domain.Message `json:"reply_to,omitempty"`
		*domain.MessageWithReply
	}{
		Type:             "message.new",
		ID:               message.ID,
		UserID:           sessionUser.PublicID,
		ReplyTo:          message.ReplyToMessage,
		MessageWithReply: message,
	}

	b, err := json.Marshal(outMsg)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "internal_error",
			"message": "internal error",
		})
	}

	recipientIDs := make([]int, 0)

	switch chat.Type {
	case "private":
		if other := h.chatApp.GetOtherMember(chat, sessionUser.ID); other != nil {
			recipientIDs = append(recipientIDs, other.ID)
			h.wsHub.SendToUser(other.ID, b)
		}
	case "group":
		members, err := h.chatApp.GetGroupMembers(c.Context(), chat.ID)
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
		for i := range members {
			member := members[i]
			if member.MemberID == sessionUser.ID {
				continue
			}
			recipientIDs = append(recipientIDs, member.MemberID)
			h.wsHub.SendToUser(member.MemberID, b)
		}
	}

	h.wsHub.SendToUser(sessionUser.ID, b)

	if h.pushApp != nil && len(recipientIDs) > 0 {
		senderName := sessionUser.Username
		if sessionUser.DisplayName != nil && *sessionUser.DisplayName != "" {
			senderName = *sessionUser.DisplayName
		}

		targets := make([]int, 0, len(recipientIDs))
		for _, recipientID := range recipientIDs {
			if recipientID == sessionUser.ID {
				continue
			}
			targets = append(targets, recipientID)
		}

		if len(targets) > 0 {
			mutedUserIDs, err := h.chatApp.GetMutedUserIDs(chat.ID, targets)
			if err != nil {
				logger.LogError(err.Error(), "message-handler")
			}

			if len(mutedUserIDs) > 0 {
				muted := make(map[int]bool, len(mutedUserIDs))
				for _, mutedUserID := range mutedUserIDs {
					muted[mutedUserID] = true
				}

				filteredTargets := make([]int, 0, len(targets))
				for _, target := range targets {
					if muted[target] {
						continue
					}
					filteredTargets = append(filteredTargets, target)
				}
				targets = filteredTargets
			}
		}

		if len(targets) > 0 {
			go func() {
				if err := h.pushApp.NotifyNewMessage(context.Background(), targets, chat.ID, senderName); err != nil {
					logger.LogError(err.Error(), "message-handler")
				}
			}()
		}
	}

	return c.JSON(message)
}
