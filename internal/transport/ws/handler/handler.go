package handler

import (
	"context"
	"encoding/json"
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/domain"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/activity"
	"github.com/ephmrl-team/bloom-backend/internal/transport/ws/events"
	"github.com/ephmrl-team/bloom-backend/internal/transport/ws/types"
	"github.com/gofiber/websocket/v2"
)

const (
	pongWait       = 60 * time.Second
	maxMessageSize = 4 << 10
)

func HandleWS(hub *types.Hub, activity *activity.Tracker) func(c *websocket.Conn) {
	return func(c *websocket.Conn) {
		defer c.Close()
		clientToken := c.Query("token")

		session, err := hub.SessionApp.GetSession(clientToken)
		if err != nil {
			c.WriteMessage(websocket.TextMessage, []byte("Unauthorized"))
			return
		}

		client := types.NewClient(hub, c, session.UserID, session.ID)

		hub.RegisterUser(session.UserID, session.ID, client)
		_ = hub.Presence.Touch(session.UserID)
		activity.TrackUserActivity(session.UserID)
		go client.WritePump()

		defer func() {
			if chatID, offline := hub.CloseActiveChat(client); offline {
				notifyChatPresenceByID(hub, session.UserID, session.PublicID, chatID, false)
			}
			hub.UnregisterUser(session.UserID, session.ID, client)
			hub.LeaveAllRooms(client)
			client.Close()
		}()

		c.SetReadLimit(maxMessageSize)

		if _, err := hub.SessionApp.GetSession(clientToken); err != nil {
			return
		}

		c.SetReadDeadline(time.Now().Add(pongWait))
		c.SetPongHandler(func(string) error {
			if _, err := hub.SessionApp.GetSession(clientToken); err != nil {
				return err
			}
			c.SetReadDeadline(time.Now().Add(pongWait))
			_ = hub.Presence.Touch(session.UserID)
			activity.TrackUserActivity(session.UserID)
			return nil
		})

		for {
			_, message, err := c.ReadMessage()
			if err != nil {
				break
			}

			var chatEvent domain.SocketChatEvent
			if err := json.Unmarshal(message, &chatEvent); err != nil {
				continue
			}

			switch chatEvent.Type {
			case "chat.open":
				handleChatOpen(hub, session, client, chatEvent.ChatID)
			case "chat.close":
				handleChatClose(hub, session, client, chatEvent.ChatID)
			case "typing.start":
				handleTyping(hub, session, chatEvent.ChatID, true)
			case "typing.stop":
				handleTyping(hub, session, chatEvent.ChatID, false)
			case "recording.start":
				handleRecording(hub, session, chatEvent.ChatID, true)
			case "recording.stop":
				handleRecording(hub, session, chatEvent.ChatID, false)
			}
		}
	}
}

func handleChatOpen(hub *types.Hub, session *domain.Session, client *types.Client, chatID int) {
	if chatID <= 0 {
		return
	}

	peerID, err := hub.Chats.GetChatPeer(context.Background(), session.UserID, chatID)
	if err != nil {
		events.SendError(client, "chat not found")
		return
	}

	closedChatID, opened := hub.OpenChat(client, chatID)
	if closedChatID != 0 {
		notifyChatPresenceByID(hub, session.UserID, session.PublicID, closedChatID, false)
	}
	if opened {
		notifyChatPresence(hub, session.UserID, session.PublicID, chatID, peerID, true)
	}
}

func handleChatClose(hub *types.Hub, session *domain.Session, client *types.Client, chatID int) {
	if chatID <= 0 {
		return
	}

	closedChatID, offline := hub.CloseChat(client, chatID)
	if offline {
		notifyChatPresenceByID(hub, session.UserID, session.PublicID, closedChatID, false)
	}
}
