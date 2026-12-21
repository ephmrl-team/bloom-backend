package chat

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/gofiber/fiber/v2"
)

func (h *ChatHandler) GetChatByID(c *fiber.Ctx) error {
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

	muteInfo, err := h.chatApp.GetChatMuteInfo(c.Context(), session.UserID, chat.ID)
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

	pinInfo, err := h.chatApp.GetChatPinInfo(c.Context(), session.UserID, chat.ID)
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

	if chat.Type == "group" {
		member, err := h.chatApp.GetGroupMember(c.Context(), session.UserID, chat.ID)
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

		invitedBy, err := h.userApp.GetUserByID(member.InvitedByID)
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

		var handshake *domain.Handshake
		var encryptedGroupKey *domain.EncryptedGroupKey

		encryptedGroupKey = &member.EncryptedGroupKey
		handshake = &member.Handshake

		if member.Role == "creator" {
			handshake = nil
			encryptedGroupKey = nil
			invitedBy = nil
		}

		return c.JSON(fiber.Map{
			"id":                  chat.ID,
			"type":                chat.Type,
			"title":               chat.Title,
			"role":                member.Role,
			"invited_by":          invitedBy,
			"handshake":           handshake,
			"encrypted_group_key": encryptedGroupKey,
			"is_muted":            muteInfo.IsMuted,
			"is_pinned":           pinInfo.IsPinned,
			"created_at":          chat.CreatedAt,
		})
	}

	readInfo, err := h.messageApp.GetChatReadInfo(c.Context(), session.UserID, chat.ID)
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

	readState := fiber.Map{
		"last_read_message_id": readInfo.LastReadMessageID,
		"last_read_at":         readInfo.LastReadAt,
	}

	other := h.chatApp.GetOtherMember(chat, session.UserID)

	var peerReadState fiber.Map

	if other != nil {
		peerReadInfo, err := h.messageApp.GetChatReadInfo(c.Context(), other.ID, chat.ID)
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

		peerReadState = fiber.Map{
			"last_read_message_id": peerReadInfo.LastReadMessageID,
			"last_read_at":         peerReadInfo.LastReadAt,
		}
	}

	online := false
	var lastSeenAt *time.Time
	blockedByMe := false
	blockedByPeer := false

	if other != nil {
		if blockInfo, err := h.chatApp.GetBlockInfo(session.UserID, other.ID); err == nil && blockInfo != nil {
			blockedByMe = blockInfo.BlockedByMe
			blockedByPeer = blockInfo.BlockedByPeer
		}
		online = h.wsHub.IsInChat(other.ID, chat.ID)
		lastSeenAt, _ = h.presenceApp.GetLastSeen(other.ID)
		if blockedByMe || blockedByPeer {
			online = false
			lastSeenAt = nil
		}
	}

	return c.JSON(fiber.Map{
		"id":                 chat.ID,
		"type":               chat.Type,
		"members":            chat.Members,
		"handshake":          chat.Handshake,
		"read_state":         readState,
		"peer_read_state":    peerReadState,
		"online":             online,
		"last_seen_at":       lastSeenAt,
		"is_muted":           muteInfo.IsMuted,
		"is_pinned":          pinInfo.IsPinned,
		"is_blocked_by_me":   blockedByMe,
		"is_blocked_by_peer": blockedByPeer,
		"created_at":         chat.CreatedAt,
	})
}
