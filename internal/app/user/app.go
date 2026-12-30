package user

import (
	"github.com/ephmrl-team/bloom-backend/internal/bunny/objectstorage"
	"github.com/ephmrl-team/bloom-backend/internal/config"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/keyedlock"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/upload"
	"github.com/redis/go-redis/v9"
)

type UserApp struct {
	users        UserRepo
	presence     PresenceCleaner
	rdb          *redis.Client
	storage      *objectstorage.Storage
	avatar       config.AvatarConfig
	uploads      *upload.Tracker
	locks        *keyedlock.Locks
	mediaUploads MediaUploads
}

func NewUserApp(
	users UserRepo,
	presence PresenceCleaner,
	rdb *redis.Client,
	storage *objectstorage.Storage,
	avatar config.AvatarConfig,
	mediaUploads MediaUploads,
) *UserApp {
	return &UserApp{
		users:        users,
		presence:     presence,
		rdb:          rdb,
		storage:      storage,
		avatar:       avatar,
		mediaUploads: mediaUploads,
		uploads: upload.NewTracker(upload.Limits{
			MaxPending:   avatar.MaxPending,
			MaxPerWindow: avatar.PresignPerHour,
			Window:       config.DefaultAvatarPresignWindow,
			MaxPerDay:    avatar.PresignPerDay,
			DayWindow:    config.DefaultAvatarPresignDayWindow,
			TTL:          avatar.UploadTTL(),
		}),
		locks: keyedlock.New(),
	}
}
