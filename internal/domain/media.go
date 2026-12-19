package domain

import (
	"errors"
	"time"
)

var (
	ErrMediaDailyQuotaExceeded = errors.New("media daily quota exceeded")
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
	Exists  bool         `json:"exists"`
	FileURL string       `json:"file_url"`
	Size    int64        `json:"size"`
	Upload  *MediaUpload `json:"upload,omitempty"`
}

type ConfirmMediaRequest struct {
	Key string `json:"key"`
}

type ConfirmMediaResponse struct {
	Key          string `json:"key"`
	FileURL      string `json:"file_url"`
	Size         int64  `json:"size"`
	ChargedBytes int64  `json:"charged_bytes"`
}

type MediaQuotaPeriod struct {
	Limit     int64      `json:"limit"`
	Used      int64      `json:"used"`
	Reserved  int64      `json:"reserved"`
	Remaining int64      `json:"remaining"`
	Day       string     `json:"day,omitempty"`
	ResetsAt  *time.Time `json:"resets_at,omitempty"`
}

type MediaQuota struct {
	Daily       MediaQuotaPeriod `json:"daily"`
	Total       MediaQuotaPeriod `json:"total"`
	Pending     int              `json:"pending"`
	MaxFileSize int64            `json:"max_file_size"`
	MaxBlobSize int64            `json:"max_blob_size"`
	MaxPending  int              `json:"max_pending"`
}

type MediaReserveParams struct {
	UserID         int
	ContentKey     string
	UploadKey      string
	Size           int64
	Now            time.Time
	ExpiresAt      time.Time
	TotalLimit     int64
	DailyLimit     int64
	MaxPending     int
	PresignPerHour int
	PresignPerDay  int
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
	Day          time.Time `db:"day"`
	ExpiresAt    time.Time `db:"expires_at"`
	CreatedAt    time.Time `db:"created_at"`
}

type MediaConfirmParams struct {
	UserID     int
	UploadID   int64
	ContentKey string
	ActualSize int64
	Now        time.Time
	TotalLimit int64
	DailyLimit int64
}

type MediaConfirmResult struct {
	ChargedBytes int64
	ActualSize   int64
}

type MediaQuotaSnapshot struct {
	TotalUsed     int64
	DailyUsed     int64
	TotalReserved int64
	DailyReserved int64
	Pending       int
}

type MediaExpiredUpload struct {
	ID        int64  `db:"id"`
	UploadKey string `db:"upload_key"`
}
