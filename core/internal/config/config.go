package config

import (
	"crypto/ed25519"
	"errors"
	"time"

	"github.com/farhapartex/utube/core/internal/service"
	"github.com/farhapartex/utube/pkg/accesstoken"
	sharedconfig "github.com/farhapartex/utube/pkg/config"
	"github.com/farhapartex/utube/pkg/kafka"
	"github.com/farhapartex/utube/pkg/outbox"
	"github.com/farhapartex/utube/pkg/postgres"
	"github.com/farhapartex/utube/pkg/ratelimit"
	"github.com/farhapartex/utube/pkg/redis"
)

const serviceName = "core"

type Config struct {
	App        sharedconfig.App
	HTTP       sharedconfig.HTTP
	CORS       sharedconfig.CORS
	Swagger    sharedconfig.Swagger
	Postgres   postgres.Config
	Redis      redis.Config
	Kafka      kafka.Config
	Outbox     outbox.RelayConfig
	Auth       service.AuthConfig
	Session    service.SessionConfig
	JWT        JWT
	RateLimits RateLimits
}

// RateLimits are per endpoint; Default applies to every API route in addition to any specific one.
type RateLimits struct {
	Default  ratelimit.Policy
	Signup   ratelimit.Policy
	Login    ratelimit.Policy
	Refresh  ratelimit.Policy
	Activate ratelimit.Policy
}

type JWT struct {
	SigningKey  ed25519.PrivateKey
	AccessToken accesstoken.Config
}

func Load() (*Config, error) {
	var l sharedconfig.Loader

	cfg := &Config{
		App:      sharedconfig.LoadApp(&l, serviceName),
		HTTP:     sharedconfig.LoadHTTP(&l),
		CORS:     sharedconfig.LoadCORS(&l),
		Swagger:  sharedconfig.LoadSwagger(&l, true),
		Kafka:    kafka.LoadConfig(&l, serviceName),
		Postgres: loadPostgres(&l),
		Redis: redis.Config{
			Addrs:        l.Strings("REDIS_ADDRS", []string{"localhost:6379"}),
			MasterName:   l.String("REDIS_MASTER_NAME", ""),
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
		Session: service.SessionConfig{
			RefreshTokenTTL: l.Duration("REFRESH_TOKEN_TTL", 30*24*time.Hour),
		},
		Outbox: outbox.RelayConfig{
			PollInterval:    l.Duration("OUTBOX_POLL_INTERVAL", 500*time.Millisecond),
			BatchSize:       l.Int("OUTBOX_BATCH_SIZE", 100),
			PublishTimeout:  l.Duration("OUTBOX_PUBLISH_TIMEOUT", 5*time.Second),
			Retention:       l.Duration("OUTBOX_RETENTION", 7*24*time.Hour),
			CleanupInterval: l.Duration("OUTBOX_CLEANUP_INTERVAL", time.Hour),
		},
	}

	cfg.JWT = loadJWT(&l)
	cfg.RateLimits = RateLimits{
		Default:  ratelimit.LoadPolicy(&l, "RATE_LIMIT_DEFAULT", "default", "100/1m"),
		Signup:   ratelimit.LoadPolicy(&l, "RATE_LIMIT_SIGNUP", "signup", "5/1h"),
		Login:    ratelimit.LoadPolicy(&l, "RATE_LIMIT_LOGIN", "login", "10/1m"),
		Refresh:  ratelimit.LoadPolicy(&l, "RATE_LIMIT_REFRESH", "refresh", "30/1m"),
		Activate: ratelimit.LoadPolicy(&l, "RATE_LIMIT_ACTIVATE", "activate", "10/1m"),
	}

	if err := l.Err(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// loadJWT requires a signing key; there is deliberately no default so a weak key can never ship.
func loadJWT(l *sharedconfig.Loader) JWT {
	cfg := JWT{
		AccessToken: accesstoken.Config{
			Issuer:   l.String("JWT_ISSUER", "utube-core"),
			Audience: l.String("JWT_AUDIENCE", "utube"),
			TTL:      l.Duration("ACCESS_TOKEN_TTL", 15*time.Minute),
		},
	}

	raw := l.String("JWT_SIGNING_KEY", "")
	if raw == "" {
		l.Check(errors.New("config: JWT_SIGNING_KEY is required, generate one with: make jwt-key"))
		return cfg
	}
	key, err := accesstoken.ParseSigningKey(raw)
	l.Check(err)
	cfg.SigningKey = key
	return cfg
}

// MigrationConfig is what cmd/migrate needs; it avoids requiring secrets such as the JWT key.
type MigrationConfig struct {
	App      sharedconfig.App
	Postgres postgres.Config
}

func LoadMigration() (*MigrationConfig, error) {
	var l sharedconfig.Loader
	cfg := &MigrationConfig{
		App:      sharedconfig.LoadApp(&l, serviceName),
		Postgres: loadPostgres(&l),
	}
	if err := l.Err(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func loadPostgres(l *sharedconfig.Loader) postgres.Config {
	return postgres.Config{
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
	}
}
