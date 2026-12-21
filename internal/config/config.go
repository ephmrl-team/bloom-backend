package config

import (
	"log"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Server struct {
		Host string
		Port int
	}
	Database struct {
		Driver                 string
		Host                   string
		Port                   int
		User                   string
		Password               string
		DBName                 string `mapstructure:"dbname"`
		MaxOpenConns           int    `mapstructure:"max_open_conns"`
		MaxIdleConns           int    `mapstructure:"max_idle_conns"`
		ConnMaxLifetimeMinutes int    `mapstructure:"conn_max_lifetime_minutes"`
	}
	Redis struct {
		Adress   string
		Password string
	}
	JWT struct {
		Secret      string
		ExpireHours int `mapstructure:"expire_hours"`
	}
	Metrics struct {
		PrometheusSecret string `mapstructure:"prometheus_secret"`
	}
	RateLimit struct {
		Enabled                  bool `mapstructure:"enabled"`
		AuthRequestsPerMinute    int  `mapstructure:"auth_requests_per_minute"`
		GeneralRequestsPerMinute int  `mapstructure:"general_requests_per_minute"`
		WindowMinutes            int  `mapstructure:"window_minutes"`
	} `mapstructure:"rate_limit"`
	Push struct {
		Enabled     bool   `mapstructure:"enabled"`
		KeyID       string `mapstructure:"key_id"`
		TeamID      string `mapstructure:"team_id"`
		KeyPath     string `mapstructure:"key_path"`
		Topic       string `mapstructure:"topic"`
		Environment string `mapstructure:"environment"`
	} `mapstructure:"push"`
	Bunny struct {
		Storage struct {
			Zone             string `mapstructure:"zone"`
			Password         string `mapstructure:"password"`
			ReadOnlyPassword string `mapstructure:"read_only_password"`
			Endpoint         string `mapstructure:"endpoint"`
			Region           string `mapstructure:"region"`
		} `mapstructure:"storage"`
		CDN struct {
			BaseURL string `mapstructure:"base_url"`
		} `mapstructure:"cdn"`
		Files struct {
			Storage struct {
				Zone             string `mapstructure:"zone"`
				Password         string `mapstructure:"password"`
				ReadOnlyPassword string `mapstructure:"read_only_password"`
				Endpoint         string `mapstructure:"endpoint"`
				Region           string `mapstructure:"region"`
			} `mapstructure:"storage"`
			CDN struct {
				BaseURL string `mapstructure:"base_url"`
			} `mapstructure:"cdn"`
		} `mapstructure:"files"`
	} `mapstructure:"bunny"`
	Avatar AvatarConfig `mapstructure:"avatar"`
	Media  MediaConfig  `mapstructure:"media"`
}

func LoadConfig(path string) *Config {
	viper.SetConfigFile(path)
	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("Error reading config file: %v", err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		log.Fatalf("Error unmarshalling config: %v", err)
	}

	return &cfg
}

const (
	DefaultDBMaxOpenConns           = 25
	DefaultDBMaxIdleConns           = 25
	DefaultDBConnMaxLifetimeMinutes = 5
)

func (c *Config) DatabaseMaxOpenConns() int {
	if c.Database.MaxOpenConns <= 0 {
		return DefaultDBMaxOpenConns
	}
	return c.Database.MaxOpenConns
}

func (c *Config) DatabaseMaxIdleConns() int {
	if c.Database.MaxIdleConns <= 0 {
		return DefaultDBMaxIdleConns
	}
	return c.Database.MaxIdleConns
}

func (c *Config) DatabaseConnMaxLifetime() time.Duration {
	if c.Database.ConnMaxLifetimeMinutes <= 0 {
		return time.Duration(DefaultDBConnMaxLifetimeMinutes) * time.Minute
	}
	return time.Duration(c.Database.ConnMaxLifetimeMinutes) * time.Minute
}

func (c *Config) JWTExpireDuration() time.Duration {
	return time.Duration(c.JWT.ExpireHours) * time.Hour
}

func (c *Config) RateLimitWindow() time.Duration {
	return time.Duration(c.RateLimit.WindowMinutes) * time.Minute
}
