package session

import "github.com/ephmrl-team/bloom-backend/internal/transport/ws/types"

type SessionHandler struct {
	sessionApp SessionApp
	chatsRepo  ChatsRepo
	wsHub      *types.Hub
}

func NewSessionHandler(sessionApp SessionApp, chatsRepo ChatsRepo, wsHub *types.Hub) *SessionHandler {
	return &SessionHandler{
		sessionApp: sessionApp,
		chatsRepo:  chatsRepo,
		wsHub:      wsHub,
	}
}
