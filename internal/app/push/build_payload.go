package push

import (
	"encoding/json"
)

func buildMessagePayload(chatID int, senderName string) ([]byte, error) {
	title := "Bloom"
	body := "You have a new message"
	if senderName != "" {
		title = senderName
		body = "Sent you a message"
	}

	payload := map[string]any{
		"aps": map[string]any{
			"alert": map[string]string{
				"title": title,
				"body":  body,
			},
			"sound": "default",
		},
		"chat_id": chatID,
	}

	return json.Marshal(payload)
}
