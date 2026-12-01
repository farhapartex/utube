package config

import (
	sharedconfig "github.com/farhapartex/utube/pkg/config"
)

const serviceName = "notification"

type Config struct {
	App  sharedconfig.App
	HTTP sharedconfig.HTTP
	CORS sharedconfig.CORS
}

func Load() (*Config, error) {
	var l sharedconfig.Loader

	cfg := &Config{
		App:  sharedconfig.LoadApp(&l, serviceName),
		HTTP: sharedconfig.LoadHTTP(&l),
		CORS: sharedconfig.LoadCORS(&l),
	}

	if err := l.Err(); err != nil {
		return nil, err
	}
	return cfg, nil
}
