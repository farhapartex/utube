package config

import (
	"time"

	"github.com/farhapartex/utube/notification/internal/email"
	sharedconfig "github.com/farhapartex/utube/pkg/config"
	"github.com/farhapartex/utube/pkg/kafka"
	"github.com/farhapartex/utube/pkg/mongo"
)

const serviceName = "notification"

type Config struct {
	App   sharedconfig.App
	HTTP  sharedconfig.HTTP
	CORS  sharedconfig.CORS
	Mongo mongo.Config
	Kafka Kafka
	SMTP  email.SMTPConfig
	Email Email
}

type Kafka struct {
	kafka.Config
	EventsGroup string
	EmailGroup  string
}

type Email struct {
	BrandName    string
	UIBaseURL    string
	MaxAttempts  int
	RetryBackoff time.Duration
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
		Kafka: Kafka{
			Config:      kafka.LoadConfig(&l, serviceName),
			EventsGroup: l.String("KAFKA_EVENTS_GROUP", serviceName),
			EmailGroup:  l.String("KAFKA_EMAIL_GROUP", serviceName+"-email"),
		},
		SMTP: email.SMTPConfig{
			Host:        l.String("SMTP_HOST", "localhost"),
			Port:        l.Int("SMTP_PORT", 1025),
			Username:    l.String("SMTP_USERNAME", ""),
			Password:    l.String("SMTP_PASSWORD", ""),
			FromAddress: l.String("SMTP_FROM_ADDRESS", "no-reply@utube.local"),
			FromName:    l.String("SMTP_FROM_NAME", "U-tube"),
			TLSPolicy:   l.String("SMTP_TLS_POLICY", "mandatory"),
			Timeout:     l.Duration("SMTP_TIMEOUT", 10*time.Second),
		},
		Email: Email{
			BrandName:    l.String("EMAIL_BRAND_NAME", "U-tube"),
			UIBaseURL:    l.String("UI_BASE_URL", "http://localhost:3000"),
			MaxAttempts:  l.Int("EMAIL_MAX_ATTEMPTS", 3),
			RetryBackoff: l.Duration("EMAIL_RETRY_BACKOFF", time.Second),
		},
	}

	if err := l.Err(); err != nil {
		return nil, err
	}
	return cfg, nil
}
