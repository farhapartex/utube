package postgres

import (
	"time"

	"github.com/farhapartex/utube/pkg/config"
)

// LoadConfig reads a Postgres config from env variables starting with prefix, e.g. "POSTGRES_"
// reads POSTGRES_HOST, POSTGRES_PORT and so on. A service with several databases uses one prefix each.
func LoadConfig(l *config.Loader, prefix, defaultDB string) Config {
	return Config{
		Host:            l.String(prefix+"HOST", "localhost"),
		Port:            l.Int(prefix+"PORT", 5432),
		User:            l.String(prefix+"USER", "postgres"),
		Password:        l.String(prefix+"PASSWORD", ""),
		Name:            l.String(prefix+"DB", defaultDB),
		SSLMode:         l.String(prefix+"SSLMODE", "disable"),
		MaxOpenConns:    l.Int(prefix+"MAX_OPEN_CONNS", 50),
		MaxIdleConns:    l.Int(prefix+"MAX_IDLE_CONNS", 25),
		ConnMaxLifetime: l.Duration(prefix+"CONN_MAX_LIFETIME", 30*time.Minute),
		ConnMaxIdleTime: l.Duration(prefix+"CONN_MAX_IDLE_TIME", 5*time.Minute),
		SlowThreshold:   l.Duration(prefix+"SLOW_THRESHOLD", 200*time.Millisecond),
	}
}
