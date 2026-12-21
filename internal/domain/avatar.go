package domain

import (
	"encoding/base64"
	"strings"
)

const (
	minThumbhashBytes = 5
	maxThumbhashBytes = 25
)

var thumbhashEncodings = []*base64.Encoding{
	base64.RawStdEncoding,
	base64.StdEncoding,
	base64.RawURLEncoding,
	base64.URLEncoding,
}

type PresignAvatarRequest struct {
	ContentType string `json:"content_type"`
}

type ConfirmAvatarRequest struct {
	Key       string  `json:"key"`
	Thumbhash *string `json:"thumbhash"`
}

func NormalizeThumbhash(value string) (string, bool) {
	value = strings.TrimSpace(value)
	if value == "" || len(value) > 64 {
		return "", false
	}

	var decoded []byte
	var err error
	for _, encoding := range thumbhashEncodings {
		decoded, err = encoding.DecodeString(value)
		if err == nil {
			break
		}
	}
	if err != nil || len(decoded) < minThumbhashBytes || len(decoded) > maxThumbhashBytes {
		return "", false
	}

	return base64.RawStdEncoding.EncodeToString(decoded), true
}
