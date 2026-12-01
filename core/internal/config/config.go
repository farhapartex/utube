package config

import (
	"time"

	"github.com/farhapartex/utube/core/internal/service"
	sharedconfig "github.com/farhapartex/utube/pkg/config"
	"github.com/farhapartex/utube/pkg/kafka"
	"github.com/farhapartex/utube/pkg/outbox"
	"github.com/farhapartex/utube/pkg/postgres"
	"github.com/farhapartex/utube/pkg/redis"
)

const serviceName = "core"

type Config struct {
	App      sharedconfig.App
	HTTP     sharedconfig.HTTP
	CORS     sharedconfig.CORS
	Swagger  sharedconfig.Swagger
	Postgres postgres.Config
	Redis    redis.Config
	Kafka    kafka.Config
	Outbox   outbox.RelayConfig
	Auth     service.AuthConfig
}

func Load() (*Config, error) {
	var l sharedconfig.Loader

	cfg := &Config{
		App:     sharedconfig.LoadApp(&l, serviceName),
		HTTP:    sharedconfig.LoadHTTP(&l),
		CORS:    sharedconfig.LoadCORS(&l),
		Swagger: sharedconfig.LoadSwagger(&l, true),
		Kafka:   kafka.LoadConfig(&l, serviceName),
		Postgres: postgres.Config{
			Host:            l.String("POSTGRES_HOST", "localhost"),
			Port:            l.Int("POSTGRES_PORT", 5432),
			User:            l.String("POSTGRES_USER", "postgres"),
			Password:        l.String("POSTGRES_PASSWORD", ""),
			Name:            l.String("POSTGRES_DB", "utube_core"),
			SSLMode:         l.String("POSTGRES_SSLMODE", "disable"),
			MaxOpenConns:    l.Int("POSTGRES_MAX_OPEN_CONNS", 50),
			MaxIdleConns:    l.Int("POSTGRES_MAX_IDLE_CONNS", 25),
			ConnMaxLifetime: l.Duration("POSTGRES_CONN_MAX_LIFETIME", 30*time.Minute),
			ConnMaxIdleTime: l.Duration("POSTGRES_CONN_MAX_IDLE_TIME", 5*time.Minute),
			SlowThreshold:   l.Duration("POSTGRES_SLOW_THRESHOLD", 200*time.Millisecond),
		},
		Redis: redis.Config{
			Addr:         l.String("REDIS_ADDR", "localhost:6379"),
			Password:     l.String("REDIS_PASSWORD", ""),
			DB:           l.Int("REDIS_DB", 0),
			PoolSize:     l.Int("REDIS_POOL_SIZE", 50),
			MinIdleConns: l.Int("REDIS_MIN_IDLE_CONNS", 10),
			DialTimeout:  l.Duration("REDIS_DIAL_TIMEOUT", 5*time.Second),
			ReadTimeout:  l.Duration("REDIS_READ_TIMEOUT", 3*time.Second),
			WriteTimeout: l.Duration("REDIS_WRITE_TIMEOUT", 3*time.Second),
		},
		Auth: service.AuthConfig{
			ActivationTokenTTL: l.Duration("ACTIVATION_TOKEN_TTL", 24*time.Hour),
		},
		Outbox: outbox.RelayConfig{
			PollInterval:    l.Duration("OUTBOX_POLL_INTERVAL", 500*time.Millisecond),
			BatchSize:       l.Int("OUTBOX_BATCH_SIZE", 100),
			PublishTimeout:  l.Duration("OUTBOX_PUBLISH_TIMEOUT", 5*time.Second),
			Retention:       l.Duration("OUTBOX_RETENTION", 7*24*time.Hour),
			CleanupInterval: l.Duration("OUTBOX_CLEANUP_INTERVAL", time.Hour),
		},
	}

	if err := l.Err(); err != nil {
		return nil, err
	}
	return cfg, nil
}
