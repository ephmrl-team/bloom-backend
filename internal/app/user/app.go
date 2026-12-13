package user

import "github.com/redis/go-redis/v9"

type UserApp struct {
	users    UserRepo
	presence PresenceCleaner
	rdb      *redis.Client
}

func NewUserApp(users UserRepo, presence PresenceCleaner, rdb *redis.Client) *UserApp {
	return &UserApp{
		users:    users,
		presence: presence,
		rdb:      rdb,
	}
}
