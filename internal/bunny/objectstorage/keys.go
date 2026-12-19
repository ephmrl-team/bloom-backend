package objectstorage

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

const (
	avatarPrefix    = "avatars/"
	uploadPrefix    = "uploads/"
	mediaPrefix     = "files/"
	maxUploadKeyLen = 255
)

func MediaKey(uploadKey string) string {
	idx := strings.LastIndex(uploadKey, "/")
	if idx < 0 {
		return mediaPrefix + uploadKey
	}

	return mediaPrefix + uploadKey[idx+1:]
}

func ValidMediaContentKey(contentKey string) bool {
	if len(contentKey) != 64 {
		return false
	}

	for _, r := range contentKey {
		if (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') {
			continue
		}

		return false
	}

	return true
}

func AvatarKey(filename string) string {
	return avatarPrefix + filename
}

func ImageFilename(data []byte, extension string) string {
	sum := sha256.Sum256(data)

	return hex.EncodeToString(sum[:]) + extension
}

func UploadKey(userID int, uploadID string) string {
	return fmt.Sprintf("%s%d/%s", uploadPrefix, userID, uploadID)
}

func NewUploadKey(userID int) string {
	return UploadKey(userID, strings.ReplaceAll(uuid.New().String(), "-", ""))
}

func UploadUserPrefix(userID int) string {
	return fmt.Sprintf("%s%d/", uploadPrefix, userID)
}

func validUploadKey(key, prefix string) bool {
	if len(key) == 0 || len(key) > maxUploadKeyLen {
		return false
	}
	if !strings.HasPrefix(key, prefix) || strings.HasSuffix(key, "/") {
		return false
	}
	if strings.Contains(key, "..") || strings.Contains(key, "//") {
		return false
	}

	for _, r := range key {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= 'A' && r <= 'Z':
		case r >= '0' && r <= '9':
		case r == '.', r == '_', r == '-', r == '/':
		default:
			return false
		}
	}

	return true
}
