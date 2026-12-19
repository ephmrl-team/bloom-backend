package domain

type PresignAvatarRequest struct {
	ContentType string `json:"content_type"`
}

type ConfirmAvatarRequest struct {
	Key string `json:"key"`
}
