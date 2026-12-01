package kafka

import "errors"

type Config struct {
	Brokers  []string
	ClientID string
}

func (c Config) validate() error {
	if len(c.Brokers) == 0 {
		return errors.New("kafka: at least one broker is required")
	}
	return nil
}
