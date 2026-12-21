package exchange

import (
	"time"

	"github.com/ephmrl-team/bloom-backend/internal/transport/ws/types"
	"github.com/gofiber/websocket/v2"
)

const (
	pongWait               = 60 * time.Second
	maxExchangeMessageSize = 64 << 10
)

func HandleExchangeWS(hub *types.Hub, exchangeApp ExchangeApp) func(c *websocket.Conn) {
	return func(c *websocket.Conn) {
		defer c.Close()

		roomID := c.Query("room_id")
		if roomID == "" {
			_ = c.WriteMessage(websocket.TextMessage, []byte(`{"type":"message_error","message":"missing room id"}`))
			return
		}

		ok, err := exchangeApp.ConsumeSession(roomID)
		if err != nil {
			_ = c.WriteMessage(websocket.TextMessage, []byte(`{"type":"message_error","message":"failed to validate room"}`))
			return
		}

		if !ok {
			_ = c.WriteMessage(websocket.TextMessage, []byte(`{"type":"message_error","message":"room is full, invalid or expired"}`))
			return
		}

		client := types.NewClient(hub, c, 0, 0)
		go client.WritePump()

		roomName := "exchange:" + roomID
		hub.JoinRoom(client, roomName)

		defer func() {
			hub.LeaveRoom(client, roomName)
			client.Close()
		}()

		c.SetReadLimit(maxExchangeMessageSize)
		c.SetReadDeadline(time.Now().Add(pongWait))
		c.SetPongHandler(func(string) error {
			c.SetReadDeadline(time.Now().Add(pongWait))
			return nil
		})

		for {
			messageType, msgBytes, err := c.ReadMessage()
			if err != nil {
				break
			}

			if messageType == websocket.TextMessage {
				hub.Broadcast(roomName, msgBytes)
			}
		}
	}
}
