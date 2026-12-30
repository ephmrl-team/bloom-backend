package chat

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/gofiber/fiber/v2"
)

type chatListItem struct {
	ID              int                   `json:"id"`
	Type            string                `json:"type"`
	Members         []domain.User         `json:"members"`
	Handshake       *domain.Handshake     `json:"handshake"`
	LastMessage     *domain.Message       `json:"last_message"`
	LastReadMessage *domain.Message       `json:"last_read_message"`
	PeerReadState   chatReadStateResponse `json:"peer_read_state"`
	UnreadCount     int                   `json:"unread_count"`
	Online          bool                  `json:"online"`
	LastSeenAt      *time.Time            `json:"last_seen_at"`
	IsMuted         bool                  `json:"is_muted"`
	IsPinned        bool                  `json:"is_pinned"`
	IsBlockedByMe   bool                  `json:"is_blocked_by_me"`
	IsBlockedByPeer bool                  `json:"is_blocked_by_peer"`
	SharedWallpaper *domain.ChatWallpaper `json:"shared_wallpaper,omitempty"`
	LocalWallpaper  *domain.ChatWallpaper `json:"local_wallpaper,omitempty"`
	CreatedAt       time.Time             `json:"created_at"`
}

func (h *ChatHandler) GetChatsByUserID(c *fiber.Ctx) error {
	sessionVal := c.Locals("session")
	session, ok := sessionVal.(*domain.Session)
	if !ok {
		return fiber.ErrUnauthorized
	}

	chats, err := h.chatApp.GetChatsByUserID(session.UserID)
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

	otherIDs := make([]int, 0, len(chats))
	seenOther := make(map[int]bool, len(chats))
	for i := range chats {
		if chats[i].Type != "private" {
			continue
		}
		for j := range chats[i].Members {
			if chats[i].Members[j].ID != session.UserID {
				if !seenOther[chats[i].Members[j].ID] {
					seenOther[chats[i].Members[j].ID] = true
					otherIDs = append(otherIDs, chats[i].Members[j].ID)
				}
				break
			}
		}
	}

	lastSeen, err := h.presenceApp.GetLastSeenMany(otherIDs)
	if err != nil {
		lastSeen = nil
	}

	responseChats := make([]chatListItem, 0, len(chats))

	for i := range chats {
		chat := chats[i]
		if chat.Type != "private" {
			continue
		}

		var other *domain.User
		for j := range chat.Members {
			if chat.Members[j].ID != session.UserID {
				other = &chat.Members[j]
				break
			}
		}

		online := false
		var lastSeenAt *time.Time
		if other != nil {
			online = h.wsHub.IsInChat(other.ID, chat.ID)
			lastSeenAt = lastSeen[other.ID]
		}

		if chat.IsBlockedByMe || chat.IsBlockedByPeer {
			online = false
			lastSeenAt = nil
		}

		responseChats = append(responseChats, chatListItem{
			ID:              chat.ID,
			Type:            chat.Type,
			Members:         chat.Members,
			Handshake:       chat.Handshake,
			LastMessage:     chat.LastMessage,
			LastReadMessage: chat.LastReadMessage,
			PeerReadState: chatReadStateResponse{
				LastReadMessageID: chat.PeerLastReadMessageID,
				LastReadAt:        chat.PeerLastReadAt,
			},
			UnreadCount:     chat.UnreadCount,
			Online:          online,
			LastSeenAt:      lastSeenAt,
			IsMuted:         chat.IsMuted,
			IsPinned:        chat.IsPinned,
			IsBlockedByMe:   chat.IsBlockedByMe,
			IsBlockedByPeer: chat.IsBlockedByPeer,
			SharedWallpaper: chat.SharedWallpaper,
			LocalWallpaper:  chat.LocalWallpaper,
			CreatedAt:       chat.CreatedAt,
		})
	}

	return c.JSON(responseChats)
}
