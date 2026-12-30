package domain

import (
	"errors"
	"time"
)

const MaxMediaMetaSize = 8 << 10

var (
	ErrMediaTotalQuotaExceeded = errors.New("media total quota exceeded")
	ErrMediaTooManyPending     = errors.New("too many pending media uploads")
	ErrMediaRateLimited        = errors.New("media upload rate limited")
	ErrMediaUploadNotFound     = errors.New("media upload not found")
	ErrMediaUploadExpired      = errors.New("media upload expired")
	ErrMediaKeyConflict        = errors.New("media key conflict")
)

type PresignMediaRequest struct {
	Key  string `json:"key"`
	Size int64  `json:"size"`
}

type MediaUpload struct {
	URL       string            `json:"url"`
	Method    string            `json:"method"`
	Headers   map[string]string `json:"headers"`
	ExpiresAt time.Time         `json:"expires_at"`
}

type PresignMediaResponse struct {
	Key     string       `json:"key"`
	FileURL string       `json:"file_url"`
	Size    int64        `json:"size"`
	Upload  *MediaUpload `json:"upload,omitempty"`
}

type ConfirmMediaRequest struct {
	Key  string `json:"key"`
	Meta string `json:"meta,omitempty"`
}

type ConfirmMediaResponse struct {
	Key          string `json:"key"`
	FileURL      string `json:"file_url"`
	Size         int64  `json:"size"`
	ChargedBytes int64  `json:"charged_bytes"`
	UploadID     int64  `json:"upload_id"`
}

type MediaUploadRef struct {
	UploadID int64 `db:"upload_id"`
	UserID   int   `db:"user_id"`
}

type MediaQuotaPeriod struct {
	Limit     int64 `json:"limit"`
	Used      int64 `json:"used"`
	Reserved  int64 `json:"reserved"`
	Remaining int64 `json:"remaining"`
}

type MediaQuota struct {
	Total       MediaQuotaPeriod `json:"total"`
	Pending     int              `json:"pending"`
	MaxFileSize int64            `json:"max_file_size"`
	MaxBlobSize int64            `json:"max_blob_size"`
	MaxPending  int              `json:"max_pending"`
}

type MediaFile struct {
	ID          int64      `json:"id"`
	Key         string     `json:"key"`
	FileURL     string     `json:"file_url"`
	Size        int64      `json:"size"`
	Meta        string     `json:"meta,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	ConfirmedAt *time.Time `json:"confirmed_at,omitempty"`
}

type MediaFileList struct {
	Items      []MediaFile `json:"items"`
	NextCursor int64       `json:"next_cursor,omitempty"`
	HasMore    bool        `json:"has_more"`
}

type MediaReserveParams struct {
	UserID         int
	ContentKey     string
	UploadKey      string
	Size           int64
	Now            time.Time
	ExpiresAt      time.Time
	TotalLimit     int64
	MaxPending     int
	PresignPerHour int
}

type MediaReserveResult struct {
	ID        int64
	UploadKey string
	Size      int64
	ExpiresAt time.Time
	Reused    bool
}

type MediaUploadRecord struct {
	ID           int64     `db:"id"`
	UserID       int       `db:"user_id"`
	ContentKey   string    `db:"content_key"`
	UploadKey    string    `db:"upload_key"`
	Size         int64     `db:"size"`
	ActualSize   int64     `db:"actual_size"`
	ChargedBytes int64     `db:"charged_bytes"`
	Status       string    `db:"status"`
	Meta         string    `db:"meta"`
	Day          time.Time `db:"day"`
	ExpiresAt    time.Time `db:"expires_at"`
	CreatedAt    time.Time `db:"created_at"`
}

type MediaConfirmParams struct {
	UserID     int
	UploadID   int64
	ActualSize int64
	Meta       string
	Now        time.Time
	TotalLimit int64
}

type MediaConfirmResult struct {
	ChargedBytes int64
	ActualSize   int64
}

type MediaQuotaSnapshot struct {
	TotalUsed     int64
	TotalReserved int64
	Pending       int
}

type MediaExpiredUpload struct {
	ID        int64  `db:"id"`
	UploadKey string `db:"upload_key"`
}

type MediaFileRecord struct {
	ID           int64      `db:"id"`
	UserID       int        `db:"user_id"`
	ContentKey   string     `db:"content_key"`
	UploadKey    string     `db:"upload_key"`
	ActualSize   int64      `db:"actual_size"`
	ChargedBytes int64      `db:"charged_bytes"`
	Status       string     `db:"status"`
	Meta         string     `db:"meta"`
	CreatedAt    time.Time  `db:"created_at"`
	ConfirmedAt  *time.Time `db:"confirmed_at"`
}

type MediaDeleteState struct {
	ID        int64  `db:"id"`
	UserID    int    `db:"user_id"`
	UploadKey string `db:"upload_key"`
	Status    string `db:"status"`
}

type MediaDeletingUpload struct {
	ID        int64  `db:"id"`
	UserID    int    `db:"user_id"`
	UploadKey string `db:"upload_key"`
}
