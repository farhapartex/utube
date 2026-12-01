package kafka

import "github.com/farhapartex/utube/pkg/config"

func LoadConfig(l *config.Loader, defaultClientID string) Config {
	return Config{
		Brokers:  l.Strings("KAFKA_BROKERS", []string{"localhost:9094"}),
		ClientID: l.String("KAFKA_CLIENT_ID", defaultClientID),
	}
}
