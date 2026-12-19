package objectstorage

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

const (
	cacheControl       = "public, max-age=31536000, immutable"
	contentDisposition = "inline"
)

type PresignedUpload struct {
	URL       string            `json:"url"`
	Method    string            `json:"method"`
	Headers   map[string]string `json:"headers"`
	Key       string            `json:"key"`
	ExpiresAt time.Time         `json:"expires_at"`
}

func (s *Storage) PresignUpload(
	key string,
	contentType string,
	maxSize int64,
	expires time.Duration,
) (*PresignedUpload, error) {
	if expires <= 0 {
		expires = 15 * time.Minute
	}

	request, err := s.presigner.PresignPutObject(
		context.Background(),
		&s3.PutObjectInput{
			Bucket:      aws.String(s.bucket),
			Key:         aws.String(key),
			ContentType: aws.String(contentType),
		},
		func(options *s3.PresignOptions) {
			options.Expires = expires
		},
	)
	if err != nil {
		return nil, fmt.Errorf("cannot presign upload: %w", err)
	}

	headers := make(map[string]string, len(request.SignedHeader))
	for name, values := range request.SignedHeader {
		if len(values) == 0 {
			continue
		}
		headers[name] = values[0]
	}
	headers["Content-Type"] = contentType

	return &PresignedUpload{
		URL:       request.URL,
		Method:    http.MethodPut,
		Headers:   headers,
		Key:       key,
		ExpiresAt: time.Now().Add(expires),
	}, nil
}
