package config

import "time"

const (
	DefaultAvatarMaxSize          = 5 << 20
	avatarUploadOverhead          = 64 << 10
	DefaultAvatarMaxPending       = 3
	DefaultAvatarPresignPerHour   = 10
	DefaultAvatarPresignPerDay    = 20
	DefaultAvatarPresignWindow    = time.Hour
	DefaultAvatarPresignDayWindow = 24 * time.Hour
	DefaultAvatarUploadTTLMinutes = 10
)

type AvatarConfig struct {
	MaxSize          int64 `mapstructure:"max_size"`
	MaxUploadSize    int64 `mapstructure:"max_upload_size"`
	MaxPending       int   `mapstructure:"max_pending"`
	PresignPerHour   int   `mapstructure:"presign_per_hour"`
	PresignPerDay    int   `mapstructure:"presign_per_day"`
	UploadTTLMinutes int   `mapstructure:"upload_ttl_minutes"`
}

func (a AvatarConfig) UploadTTL() time.Duration {
	return time.Duration(a.UploadTTLMinutes) * time.Minute
}

func (a AvatarConfig) withDefaults() AvatarConfig {
	if a.MaxSize <= 0 {
		a.MaxSize = DefaultAvatarMaxSize
	}
	if a.MaxUploadSize < a.MaxSize {
		a.MaxUploadSize = a.MaxSize + avatarUploadOverhead
	}
	if a.MaxPending <= 0 {
		a.MaxPending = DefaultAvatarMaxPending
	}
	if a.PresignPerHour <= 0 {
		a.PresignPerHour = DefaultAvatarPresignPerHour
	}
	if a.PresignPerDay <= 0 {
		a.PresignPerDay = DefaultAvatarPresignPerDay
	}
	if a.UploadTTLMinutes <= 0 {
		a.UploadTTLMinutes = DefaultAvatarUploadTTLMinutes
	}

	return a
}

func (c *Config) AvatarSettings() AvatarConfig {
	return c.Avatar.withDefaults()
}
