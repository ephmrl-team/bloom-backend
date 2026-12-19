package media

import (
	"github.com/ephmrl-team/bloom-backend/internal/bunny/objectstorage"
	"github.com/ephmrl-team/bloom-backend/internal/config"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/keyedlock"
)

const (
	mediaContentType = "application/octet-stream"
	cleanupBatchSize = 100
)

type MediaApp struct {
	repo    MediaRepo
	storage *objectstorage.Storage
	cfg     config.MediaConfig
	locks   *keyedlock.Locks
}

func NewMediaApp(
	repo MediaRepo,
	storage *objectstorage.Storage,
	cfg config.MediaConfig,
) *MediaApp {
	return &MediaApp{
		repo:    repo,
		storage: storage,
		cfg:     cfg,
		locks:   keyedlock.New(),
	}
}
