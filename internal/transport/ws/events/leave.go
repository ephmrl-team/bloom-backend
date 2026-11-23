package events

import "github.com/ephmrl-team/bloom-backend/internal/transport/ws/types"

func Leave(hub *types.Hub, client *types.Client, room string) {
	hub.LeaveRoom(client, room)
}
