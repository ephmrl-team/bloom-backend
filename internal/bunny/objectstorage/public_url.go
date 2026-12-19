package objectstorage

import "strings"

func (s *Storage) PublicURL(key string) string {
	key = strings.TrimLeft(key, "/")
	if s.cdnBaseURL == "" {
		return ""
	}

	return s.cdnBaseURL + "/" + key
}
