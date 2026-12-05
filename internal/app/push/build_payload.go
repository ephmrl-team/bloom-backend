package push

import (
	"encoding/json"
)

func buildMessagePayload(chatID int, senderName string) ([]byte, error) {
	title := "Bloom"
	if senderName != "" {
		title = senderName
	}

	payload := map[string]any{
		"aps": map[string]any{
			"alert": map[string]string{
				"title": title,
				"body":  "You have a new message",
			},
			"sound": "default",
		},
		"chat_id": chatID,
	}

	return json.Marshal(payload)
}
