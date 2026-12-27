package types

import (
	"sync"
	"time"

	ChatApp "github.com/ephmrl-team/bloom-backend/internal/app/chat"
	PresenceApp "github.com/ephmrl-team/bloom-backend/internal/app/presence"
	SessionApp "github.com/ephmrl-team/bloom-backend/internal/app/session"
	"github.com/ephmrl-team/bloom-backend/internal/metrics"
	"github.com/gofiber/websocket/v2"
)

const (
	writeWait            = 10 * time.Second
	pingPeriod           = 30 * time.Second
	clientSendBufferSize = 256
)

type Client struct {
	Hub          *Hub
	Conn         *websocket.Conn
	Rooms        map[string]bool
	UserID       int
	SessionID    int
	ActiveChatID int
	Send         chan []byte
	Done         chan struct{}
	once         sync.Once
}

func NewClient(hub *Hub, conn *websocket.Conn, userID int, sessionID int) *Client {
	return &Client{
		Hub:       hub,
		Conn:      conn,
		Rooms:     make(map[string]bool),
		UserID:    userID,
		SessionID: sessionID,
		Send:      make(chan []byte, clientSendBufferSize),
		Done:      make(chan struct{}),
	}
}

func (c *Client) Close() {
	c.once.Do(func() {
		close(c.Done)
		c.Conn.Close()
	})
}

func (c *Client) WritePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := c.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}

		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}

		case <-c.Done:
			return
		}
	}
}

type Hub struct {
	mu                 sync.RWMutex
	Clients            map[string]map[*Client]bool
	ClientsByUserID    map[int]map[*Client]bool
	ClientsBySessionID map[int]map[*Client]bool
	ActiveChats        map[int]map[int]int
	SessionApp         *SessionApp.SessionApp
	Chats              *ChatApp.ChatApp
	Presence           *PresenceApp.PresenceApp
}

func NewHub(sessionApp *SessionApp.SessionApp, chats *ChatApp.ChatApp, presence *PresenceApp.PresenceApp) *Hub {
	return &Hub{
		SessionApp:         sessionApp,
		Clients:            make(map[string]map[*Client]bool),
		ClientsByUserID:    make(map[int]map[*Client]bool),
		ClientsBySessionID: make(map[int]map[*Client]bool),
		ActiveChats:        make(map[int]map[int]int),
		Chats:              chats,
		Presence:           presence,
	}
}

func (h *Hub) JoinRoom(client *Client, room string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if client.Rooms == nil {
		client.Rooms = make(map[string]bool)
	}
	client.Rooms[room] = true

	if _, ok := h.Clients[room]; !ok {
		h.Clients[room] = make(map[*Client]bool)
	}
	h.Clients[room][client] = true
}

func (h *Hub) LeaveRoom(client *Client, room string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	delete(client.Rooms, room)

	if clients, ok := h.Clients[room]; ok {
		delete(clients, client)
		if len(clients) == 0 {
			delete(h.Clients, room)
		}
	}
}

func (h *Hub) LeaveAllRooms(client *Client) {
	h.mu.Lock()
	rooms := make([]string, 0, len(client.Rooms))
	for room := range client.Rooms {
		rooms = append(rooms, room)
	}
	h.mu.Unlock()

	for _, room := range rooms {
		h.LeaveRoom(client, room)
	}
}

func (h *Hub) RegisterUser(userID int, sessionID int, client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.ClientsByUserID[userID] == nil {
		h.ClientsByUserID[userID] = make(map[*Client]bool)
	}
	h.ClientsByUserID[userID][client] = true

	if h.ClientsBySessionID[sessionID] == nil {
		h.ClientsBySessionID[sessionID] = make(map[*Client]bool)
	}
	h.ClientsBySessionID[sessionID][client] = true
	metrics.ActiveWebsocketConnections.Inc()
}

func (h *Hub) UnregisterUser(userID int, sessionID int, client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if clients, ok := h.ClientsByUserID[userID]; ok {
		delete(clients, client)
		if len(clients) == 0 {
			delete(h.ClientsByUserID, userID)
		}
	}

	if clients, ok := h.ClientsBySessionID[sessionID]; ok {
		delete(clients, client)
		if len(clients) == 0 {
			delete(h.ClientsBySessionID, sessionID)
		}
	}
	metrics.ActiveWebsocketConnections.Dec()
}

func (h *Hub) OpenChat(client *Client, chatID int) (int, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if client.ActiveChatID == chatID {
		return 0, false
	}

	closedChatID := 0
	if client.ActiveChatID != 0 {
		if h.removeActiveChatLocked(client.UserID, client.ActiveChatID) {
			closedChatID = client.ActiveChatID
		}
	}

	client.ActiveChatID = chatID

	if h.ActiveChats[client.UserID] == nil {
		h.ActiveChats[client.UserID] = make(map[int]int)
	}
	h.ActiveChats[client.UserID][chatID]++

	return closedChatID, h.ActiveChats[client.UserID][chatID] == 1
}

func (h *Hub) CloseChat(client *Client, chatID int) (int, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if client.ActiveChatID != chatID {
		return 0, false
	}

	client.ActiveChatID = 0

	if h.removeActiveChatLocked(client.UserID, chatID) {
		return chatID, true
	}

	return 0, false
}

func (h *Hub) CloseActiveChat(client *Client) (int, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()

	chatID := client.ActiveChatID
	if chatID == 0 {
		return 0, false
	}

	client.ActiveChatID = 0

	if h.removeActiveChatLocked(client.UserID, chatID) {
		return chatID, true
	}

	return 0, false
}

func (h *Hub) removeActiveChatLocked(userID int, chatID int) bool {
	chats, ok := h.ActiveChats[userID]
	if !ok {
		return false
	}

	count, ok := chats[chatID]
	if !ok {
		return false
	}

	if count <= 1 {
		delete(chats, chatID)
		if len(chats) == 0 {
			delete(h.ActiveChats, userID)
		}
		return true
	}

	chats[chatID] = count - 1

	return false
}

func (h *Hub) IsInChat(userID int, chatID int) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()

	return h.ActiveChats[userID][chatID] > 0
}

func (h *Hub) IsSessionOnline(sessionID int) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()

	return len(h.ClientsBySessionID[sessionID]) > 0
}

func (h *Hub) SendToUser(userID int, message []byte) {
	h.mu.RLock()
	clients, ok := h.ClientsByUserID[userID]
	if !ok {
		h.mu.RUnlock()
		return
	}

	activeClients := make([]*Client, 0, len(clients))
	for client := range clients {
		activeClients = append(activeClients, client)
	}
	h.mu.RUnlock()

	for _, client := range activeClients {
		select {
		case client.Send <- message:
		default:
			client.Close()
		}
	}
}

func (h *Hub) Broadcast(room string, message []byte) {
	h.mu.RLock()
	clients, ok := h.Clients[room]
	if !ok {
		h.mu.RUnlock()
		return
	}

	activeClients := make([]*Client, 0, len(clients))
	for client := range clients {
		activeClients = append(activeClients, client)
	}
	h.mu.RUnlock()

	for _, client := range activeClients {
		select {
		case client.Send <- message:
		default:
			client.Close()
		}
	}
}

func (h *Hub) DisconnectSession(sessionID int) {
	h.mu.RLock()
	targets := make([]*Client, 0, len(h.ClientsBySessionID[sessionID]))
	for client := range h.ClientsBySessionID[sessionID] {
		targets = append(targets, client)
	}
	h.mu.RUnlock()

	for _, client := range targets {
		client.Close()
	}
}

func (h *Hub) DisconnectUser(userID int) {
	type target struct {
		client    *Client
		sessionID int
	}

	h.mu.RLock()
	targets := make([]target, 0, len(h.ClientsByUserID[userID]))
	for client := range h.ClientsByUserID[userID] {
		targets = append(targets, target{client: client, sessionID: client.SessionID})
	}
	h.mu.RUnlock()

	for _, t := range targets {
		h.CloseActiveChat(t.client)
		h.LeaveAllRooms(t.client)
		h.UnregisterUser(userID, t.sessionID, t.client)
		t.client.Close()
	}

	h.mu.Lock()
	delete(h.ActiveChats, userID)
	h.mu.Unlock()
}
