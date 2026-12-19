package objectstorage

import (
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/ephmrl-team/bloom-backend/internal/config"
	"github.com/ephmrl-team/bloom-backend/internal/pkg/keyedlock"
)

const (
	DefaultEndpoint = "https://de-s3.storage.bunnycdn.com"
	DefaultRegion   = "de"
)

type Config struct {
	Bucket          string
	AccessKeyID     string
	SecretAccessKey string
	Endpoint        string
	Region          string
	CDNBaseURL      string
}

type Storage struct {
	client     *s3.Client
	bucket     string
	presigner  *s3.PresignClient
	locks      *keyedlock.Locks
	cdnBaseURL string
}

func New(appCfg *config.Config) *Storage {
	return newStorage(Config{
		Bucket:          appCfg.Bunny.Storage.Zone,
		AccessKeyID:     appCfg.Bunny.Storage.Zone,
		SecretAccessKey: appCfg.Bunny.Storage.Password,
		Endpoint:        appCfg.Bunny.Storage.Endpoint,
		Region:          appCfg.Bunny.Storage.Region,
		CDNBaseURL:      appCfg.Bunny.CDN.BaseURL,
	})
}

func NewFiles(appCfg *config.Config) *Storage {
	return newStorage(Config{
		Bucket:          appCfg.Bunny.Files.Storage.Zone,
		AccessKeyID:     appCfg.Bunny.Files.Storage.Zone,
		SecretAccessKey: appCfg.Bunny.Files.Storage.Password,
		Endpoint:        appCfg.Bunny.Files.Storage.Endpoint,
		Region:          appCfg.Bunny.Files.Storage.Region,
		CDNBaseURL:      appCfg.Bunny.Files.CDN.BaseURL,
	})
}

func newStorage(cfg Config) *Storage {
	endpoint := cfg.Endpoint
	if endpoint == "" {
		endpoint = DefaultEndpoint
	}

	region := cfg.Region
	if region == "" {
		region = DefaultRegion
	}

	cdnBaseURL := strings.TrimRight(cfg.CDNBaseURL, "/")
	if cdnBaseURL == "" && cfg.Bucket != "" {
		cdnBaseURL = "https://" + cfg.Bucket + ".b-cdn.net"
	}

	client := s3.New(s3.Options{
		Region:       region,
		BaseEndpoint: aws.String(endpoint),
		Credentials: credentials.NewStaticCredentialsProvider(
			cfg.AccessKeyID,
			cfg.SecretAccessKey,
			"",
		),
		UsePathStyle: true,
	})

	return &Storage{
		client:     client,
		bucket:     cfg.Bucket,
		presigner:  s3.NewPresignClient(client),
		locks:      keyedlock.New(),
		cdnBaseURL: cdnBaseURL,
	}
}
