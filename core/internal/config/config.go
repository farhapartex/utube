package config

import (
	"fmt"
	"time"

	"github.com/farhapartex/utube/core/pkg/cache"
	"github.com/farhapartex/utube/core/pkg/database"
)

type Config struct {
	App      AppConfig
	HTTP     HTTPConfig
	Postgres database.Config
	Redis    cache.Config
	Swagger  SwaggerConfig
}

type AppConfig struct {
	Name     string
	Env      string
	LogLevel string
}

type HTTPConfig struct {
	Host            string
	Port            int
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration
}

type SwaggerConfig struct {
	Enabled bool
}

func (h HTTPConfig) Addr() string {
	return fmt.Sprintf("%s:%d", h.Host, h.Port)
}

func (c *Config) IsProduction() bool {
	return c.App.Env == "production"
}

func Load() (*Config, error) {
	var env envLoader

	cfg := &Config{
		App: AppConfig{
			Name:     env.string("APP_NAME", "core"),
			Env:      env.string("APP_ENV", "development"),
			LogLevel: env.string("LOG_LEVEL", "info"),
		},
		HTTP: HTTPConfig{
			Host:            env.string("HTTP_HOST", "0.0.0.0"),
			Port:            env.int("HTTP_PORT", 8080),
			ReadTimeout:     env.duration("HTTP_READ_TIMEOUT", 10*time.Second),
			WriteTimeout:    env.duration("HTTP_WRITE_TIMEOUT", 15*time.Second),
			IdleTimeout:     env.duration("HTTP_IDLE_TIMEOUT", 60*time.Second),
			ShutdownTimeout: env.duration("HTTP_SHUTDOWN_TIMEOUT", 20*time.Second),
		},
		Postgres: database.Config{
			Host:            env.string("POSTGRES_HOST", "localhost"),
			Port:            env.int("POSTGRES_PORT", 5432),
			User:            env.string("POSTGRES_USER", "postgres"),
			Password:        env.string("POSTGRES_PASSWORD", ""),
			Name:            env.string("POSTGRES_DB", "utube_core"),
			SSLMode:         env.string("POSTGRES_SSLMODE", "disable"),
			MaxOpenConns:    env.int("POSTGRES_MAX_OPEN_CONNS", 50),
			MaxIdleConns:    env.int("POSTGRES_MAX_IDLE_CONNS", 25),
			ConnMaxLifetime: env.duration("POSTGRES_CONN_MAX_LIFETIME", 30*time.Minute),
			ConnMaxIdleTime: env.duration("POSTGRES_CONN_MAX_IDLE_TIME", 5*time.Minute),
			SlowThreshold:   env.duration("POSTGRES_SLOW_THRESHOLD", 200*time.Millisecond),
		},
		Redis: cache.Config{
			Addr:         env.string("REDIS_ADDR", "localhost:6379"),
			Password:     env.string("REDIS_PASSWORD", ""),
			DB:           env.int("REDIS_DB", 0),
			PoolSize:     env.int("REDIS_POOL_SIZE", 50),
			MinIdleConns: env.int("REDIS_MIN_IDLE_CONNS", 10),
			DialTimeout:  env.duration("REDIS_DIAL_TIMEOUT", 5*time.Second),
			ReadTimeout:  env.duration("REDIS_READ_TIMEOUT", 3*time.Second),
			WriteTimeout: env.duration("REDIS_WRITE_TIMEOUT", 3*time.Second),
		},
		Swagger: SwaggerConfig{
			Enabled: env.bool("SWAGGER_ENABLED", true),
		},
	}

	if err := env.Err(); err != nil {
		return nil, err
	}
	return cfg, nil
}
