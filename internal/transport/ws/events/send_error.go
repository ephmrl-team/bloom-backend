package events

import (
	"encoding/json"

	"github.com/ephmrl-team/bloom-backend/internal/transport/ws/types"
)

func SendError(client *types.Client, errMsg string) {
	outErr := struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	}{
		Type:    "message_error",
		Message: errMsg,
	}

	b, err := json.Marshal(outErr)
	if err != nil {
		return
	}

	select {
	case client.Send <- b:
	default:
		client.Close()
	}
}
