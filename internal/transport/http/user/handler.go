package user

import (
	"github.com/ephmrl-team/bloom-backend/internal/transport/ws/types"
)

type UserHandler struct {
	userApp  UserApp
	blockApp BlockApp
	chatApp  ChatApp
	wsHub    *types.Hub
}

func NewUserHandler(userApp UserApp, blockApp BlockApp, chatApp ChatApp, wsHub *types.Hub) *UserHandler {
	return &UserHandler{
		userApp:  userApp,
		blockApp: blockApp,
		chatApp:  chatApp,
		wsHub:    wsHub,
	}
}
