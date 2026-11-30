package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// envLoader reads typed environment variables and collects every parse error,
// so a misconfigured service reports all bad values at once.
type envLoader struct {
	errs []error
}

func (l *envLoader) Err() error {
	return errors.Join(l.errs...)
}

func (l *envLoader) string(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

// strings parses a comma-separated list, trimming spaces and dropping empty items.
func (l *envLoader) strings(key string, fallback []string) []string {
	v, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(v) == "" {
		return fallback
	}
	var out []string
	for item := range strings.SplitSeq(v, ",") {
		if item = strings.TrimSpace(item); item != "" {
			out = append(out, item)
		}
	}
	return out
}

func (l *envLoader) int(key string, fallback int) int {
	return parse(l, key, fallback, strconv.Atoi)
}

func (l *envLoader) bool(key string, fallback bool) bool {
	return parse(l, key, fallback, strconv.ParseBool)
}

func (l *envLoader) duration(key string, fallback time.Duration) time.Duration {
	return parse(l, key, fallback, time.ParseDuration)
}

func parse[T any](l *envLoader, key string, fallback T, fn func(string) (T, error)) T {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return fallback
	}
	out, err := fn(v)
	if err != nil {
		l.errs = append(l.errs, fmt.Errorf("config: invalid value for %s: %w", key, err))
		return fallback
	}
	return out
}
