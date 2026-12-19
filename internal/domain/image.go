package domain

import (
	"encoding/binary"
	"net/http"
)

func ImageExtension(contentType string) (string, bool) {
	switch contentType {
	case "image/jpeg", "image/jpg", "image/pjpeg", "image/jfif", "image/x-jpeg":
		return ".jpg", true
	case "image/png":
		return ".png", true
	case "image/webp":
		return ".webp", true
	case "image/heic":
		return ".heic", true
	case "image/heif":
		return ".heif", true
	case "image/avif":
		return ".avif", true
	default:
		return "", false
	}
}

func ImageContentType(data []byte) string {
	contentType := http.DetectContentType(data)
	if contentType != "application/octet-stream" {
		return contentType
	}
	if len(data) < 12 || string(data[4:8]) != "ftyp" {
		return contentType
	}

	brands := ftypBrands(data)
	switch {
	case hasBrand(brands, "avif", "avis"):
		return "image/avif"
	case hasBrand(brands, "heic", "heix", "hevc", "hevx", "heim", "heis", "hevm", "hevs"):
		return "image/heic"
	case hasBrand(brands, "mif1", "msf1"):
		return "image/heif"
	default:
		return contentType
	}
}

func ftypBrands(data []byte) []string {
	size := int(binary.BigEndian.Uint32(data[:4]))
	if size < 12 || size > len(data) {
		size = len(data)
	}

	brands := []string{string(data[8:12])}
	for i := 16; i+4 <= size; i += 4 {
		brands = append(brands, string(data[i:i+4]))
	}

	return brands
}

func hasBrand(brands []string, targets ...string) bool {
	for _, brand := range brands {
		for _, target := range targets {
			if brand == target {
				return true
			}
		}
	}

	return false
}
