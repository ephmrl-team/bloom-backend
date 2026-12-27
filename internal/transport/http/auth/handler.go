package auth

import "github.com/ephmrl-team/bloom-backend/internal/transport/ws/types"

type AuthHandler struct {
	authApp AuthApp
	wsHub   *types.Hub
}

func NewAuthHandler(authApp AuthApp, wsHub *types.Hub) *AuthHandler {
	return &AuthHandler{authApp: authApp, wsHub: wsHub}
}
