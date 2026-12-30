package chat

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/gofiber/fiber/v2"
)

type chatReadStateResponse struct {
	LastReadMessageID *int       `json:"last_read_message_id"`
	LastReadAt        *time.Time `json:"last_read_at"`
}

type chatDetailsResponse struct {
	ID              int                    `json:"id"`
	Type            string                 `json:"type"`
	Members         []domain.User          `json:"members"`
	Handshake       *domain.Handshake      `json:"handshake"`
	ReadState       chatReadStateResponse  `json:"read_state"`
	PeerReadState   *chatReadStateResponse `json:"peer_read_state"`
	Online          bool                   `json:"online"`
	LastSeenAt      *time.Time             `json:"last_seen_at"`
	IsMuted         bool                   `json:"is_muted"`
	IsPinned        bool                   `json:"is_pinned"`
	IsBlockedByMe   bool                   `json:"is_blocked_by_me"`
	IsBlockedByPeer bool                   `json:"is_blocked_by_peer"`
	SharedWallpaper *domain.ChatWallpaper  `json:"shared_wallpaper,omitempty"`
	LocalWallpaper  *domain.ChatWallpaper  `json:"local_wallpaper,omitempty"`
	CreatedAt       time.Time              `json:"created_at"`
}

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

	state, err := h.chatApp.GetChatState(c.Context(), session.UserID, id)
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

	chat := state.Chat
	readState := chatReadStateResponse{}
	if state.ReadInfo != nil {
		readState.LastReadMessageID = state.ReadInfo.LastReadMessageID
		readState.LastReadAt = state.ReadInfo.LastReadAt
	}

	other := h.chatApp.GetOtherMember(chat, session.UserID)
	var peerReadState *chatReadStateResponse
	if other != nil && state.PeerReadInfo != nil {
		peerReadState = &chatReadStateResponse{
			LastReadMessageID: state.PeerReadInfo.LastReadMessageID,
			LastReadAt:        state.PeerReadInfo.LastReadAt,
		}
	}

	online := false
	var lastSeenAt *time.Time
	blockedByMe := false
	blockedByPeer := false

	if other != nil {
		if state.BlockInfo != nil {
			blockedByMe = state.BlockInfo.BlockedByMe
			blockedByPeer = state.BlockInfo.BlockedByPeer
		}
		online = h.wsHub.IsInChat(other.ID, chat.ID)
		lastSeenAt, _ = h.presenceApp.GetLastSeen(other.ID)
		if blockedByMe || blockedByPeer {
			online = false
			lastSeenAt = nil
		}
	}

	return c.JSON(chatDetailsResponse{
		ID:              chat.ID,
		Type:            chat.Type,
		Members:         chat.Members,
		Handshake:       chat.Handshake,
		ReadState:       readState,
		PeerReadState:   peerReadState,
		Online:          online,
		LastSeenAt:      lastSeenAt,
		IsMuted:         state.Mute.IsMuted,
		IsPinned:        state.Pin.IsPinned,
		IsBlockedByMe:   blockedByMe,
		IsBlockedByPeer: blockedByPeer,
		SharedWallpaper: state.SharedWallpaper,
		LocalWallpaper:  state.LocalWallpaper,
		CreatedAt:       chat.CreatedAt,
	})
}
