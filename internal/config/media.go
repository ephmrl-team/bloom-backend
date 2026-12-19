package config

import "time"

const (
	DefaultMediaMaxFileSize            = 25 << 20
	MediaCiphertextOverhead            = 64 << 10
	DefaultMediaDailyLimit             = 256 << 20
	DefaultMediaTotalLimit             = 10 << 30
	DefaultMediaMaxPending             = 4
	DefaultMediaPresignPerHour         = 200
	DefaultMediaPresignPerDay          = 1000
	DefaultMediaUploadTTLMinutes       = 15
	DefaultMediaCleanupIntervalMinutes = 5
)

type MediaConfig struct {
	MaxFileSize            int64 `mapstructure:"max_file_size"`
	MaxBlobSize            int64 `mapstructure:"max_blob_size"`
	DailyLimit             int64 `mapstructure:"daily_limit"`
	TotalLimit             int64 `mapstructure:"total_limit"`
	MaxPending             int   `mapstructure:"max_pending"`
	PresignPerHour         int   `mapstructure:"presign_per_hour"`
	PresignPerDay          int   `mapstructure:"presign_per_day"`
	UploadTTLMinutes       int   `mapstructure:"upload_ttl_minutes"`
	CleanupIntervalMinutes int   `mapstructure:"cleanup_interval_minutes"`
}

func (m MediaConfig) UploadTTL() time.Duration {
	return time.Duration(m.UploadTTLMinutes) * time.Minute
}

func (m MediaConfig) CleanupInterval() time.Duration {
	return time.Duration(m.CleanupIntervalMinutes) * time.Minute
}

func (m MediaConfig) withDefaults() MediaConfig {
	if m.MaxFileSize <= 0 {
		m.MaxFileSize = DefaultMediaMaxFileSize
	}
	if m.MaxBlobSize < m.MaxFileSize+MediaCiphertextOverhead {
		m.MaxBlobSize = m.MaxFileSize + MediaCiphertextOverhead
	}
	if m.DailyLimit <= 0 {
		m.DailyLimit = DefaultMediaDailyLimit
	}
	if m.TotalLimit <= 0 {
		m.TotalLimit = DefaultMediaTotalLimit
	}
	if m.MaxPending <= 0 {
		m.MaxPending = DefaultMediaMaxPending
	}
	if m.PresignPerHour <= 0 {
		m.PresignPerHour = DefaultMediaPresignPerHour
	}
	if m.PresignPerDay <= 0 {
		m.PresignPerDay = DefaultMediaPresignPerDay
	}
	if m.UploadTTLMinutes <= 0 {
		m.UploadTTLMinutes = DefaultMediaUploadTTLMinutes
	}
	if m.CleanupIntervalMinutes <= 0 {
		m.CleanupIntervalMinutes = DefaultMediaCleanupIntervalMinutes
	}

	return m
}

func (c *Config) MediaSettings() MediaConfig {
	return c.Media.withDefaults()
}
