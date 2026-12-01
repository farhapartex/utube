package config

import (
	"time"

	sharedconfig "github.com/farhapartex/utube/pkg/config"
	"github.com/farhapartex/utube/pkg/events"
	"github.com/farhapartex/utube/pkg/kafka"
	"github.com/farhapartex/utube/pkg/mongo"
)

const serviceName = "notification"

type Config struct {
	App      sharedconfig.App
	HTTP     sharedconfig.HTTP
	CORS     sharedconfig.CORS
	Mongo    mongo.Config
	Consumer kafka.ConsumerConfig
}

func Load() (*Config, error) {
	var l sharedconfig.Loader

	app := sharedconfig.LoadApp(&l, serviceName)

	cfg := &Config{
		App:  app,
		HTTP: sharedconfig.LoadHTTP(&l),
		CORS: sharedconfig.LoadCORS(&l),
		Mongo: mongo.Config{
			URI:                    l.String("MONGO_URI", "mongodb://localhost:27017"),
			Database:               l.String("MONGO_DB", "utube_notification"),
			AppName:                app.Name,
			MaxPoolSize:            l.Uint64("MONGO_MAX_POOL_SIZE", 50),
			MinPoolSize:            l.Uint64("MONGO_MIN_POOL_SIZE", 5),
			MaxConnIdleTime:        l.Duration("MONGO_MAX_CONN_IDLE_TIME", 5*time.Minute),
			ConnectTimeout:         l.Duration("MONGO_CONNECT_TIMEOUT", 10*time.Second),
			ServerSelectionTimeout: l.Duration("MONGO_SERVER_SELECTION_TIMEOUT", 5*time.Second),
		},
		Consumer: kafka.ConsumerConfig{
			Config: kafka.LoadConfig(&l, serviceName),
			Group:  l.String("KAFKA_CONSUMER_GROUP", serviceName),
			Topics: l.Strings("KAFKA_CONSUMER_TOPICS", []string{events.TopicNotifications}),
		},
	}

	if err := l.Err(); err != nil {
		return nil, err
	}
	return cfg, nil
}
