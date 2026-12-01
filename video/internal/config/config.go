package config

import (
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
}

func Load() (*Config, error) {
	var l sharedconfig.Loader

	cfg := &Config{
		App:     sharedconfig.LoadApp(&l, serviceName),
		HTTP:    sharedconfig.LoadHTTP(&l),
		CORS:    sharedconfig.LoadCORS(&l),
		WriteDB: postgres.LoadConfig(&l, "POSTGRES_WRITE_", "utube_video"),
		ReadDB:  postgres.LoadConfig(&l, "POSTGRES_READ_", "utube_video_catalog"),
	}

	if err := l.Err(); err != nil {
		return nil, err
	}
	return cfg, nil
}
