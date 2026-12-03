package config

import (
	"time"

	"github.com/farhapartex/utube/pkg/accesstoken"
	sharedconfig "github.com/farhapartex/utube/pkg/config"
	"github.com/farhapartex/utube/pkg/postgres"
)

const serviceName = "video"

type Config struct {
	App  sharedconfig.App
	HTTP sharedconfig.HTTP
	CORS sharedconfig.CORS
	// WriteDB holds channels and every video state; ReadDB is the published catalog only.
	WriteDB postgres.Config
	ReadDB  postgres.Config
	// AccessToken must match core's issuer and audience; keys come from core's JWKS.
	AccessToken accesstoken.Config
	JWKS        accesstoken.RemoteKeySetConfig
}

func Load() (*Config, error) {
	var l sharedconfig.Loader

	cfg := &Config{
		App:     sharedconfig.LoadApp(&l, serviceName),
		HTTP:    sharedconfig.LoadHTTP(&l),
		CORS:    sharedconfig.LoadCORS(&l),
		WriteDB: postgres.LoadConfig(&l, "POSTGRES_WRITE_", "utube_video"),
		ReadDB:  postgres.LoadConfig(&l, "POSTGRES_READ_", "utube_video_catalog"),
		AccessToken: accesstoken.Config{
			Issuer:   l.String("JWT_ISSUER", "utube-core"),
			Audience: l.String("JWT_AUDIENCE", "utube"),
		},
		JWKS: accesstoken.RemoteKeySetConfig{
			URL:                l.String("JWKS_URL", "http://localhost:8000/.well-known/jwks.json"),
			FetchTimeout:       l.Duration("JWKS_FETCH_TIMEOUT", 3*time.Second),
			MaxAge:             l.Duration("JWKS_MAX_AGE", time.Hour),
			MinRefreshInterval: l.Duration("JWKS_MIN_REFRESH_INTERVAL", 30*time.Second),
		},
	}

	if err := l.Err(); err != nil {
		return nil, err
	}
	return cfg, nil
}
