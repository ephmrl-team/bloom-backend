package events

import "github.com/ephmrl-team/bloom-backend/internal/transport/ws/types"

func Join(hub *types.Hub, client *types.Client, room string) {
	hub.JoinRoom(client, room)
}
