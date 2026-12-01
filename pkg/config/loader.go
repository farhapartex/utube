package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Loader reads typed environment variables and collects every error,
// so a misconfigured service reports all bad values at once.
type Loader struct {
	errs []error
}

func (l *Loader) Err() error {
	return errors.Join(l.errs...)
}

// Check records a validation error found while assembling a config section.
func (l *Loader) Check(err error) {
	if err != nil {
		l.errs = append(l.errs, err)
	}
}

func (l *Loader) String(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

// Strings parses a comma-separated list, trimming spaces and dropping empty items.
func (l *Loader) Strings(key string, fallback []string) []string {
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

func (l *Loader) Int(key string, fallback int) int {
	return parse(l, key, fallback, strconv.Atoi)
}

func (l *Loader) Uint64(key string, fallback uint64) uint64 {
	return parse(l, key, fallback, func(s string) (uint64, error) { return strconv.ParseUint(s, 10, 64) })
}

func (l *Loader) Bool(key string, fallback bool) bool {
	return parse(l, key, fallback, strconv.ParseBool)
}

func (l *Loader) Duration(key string, fallback time.Duration) time.Duration {
	return parse(l, key, fallback, time.ParseDuration)
}

func parse[T any](l *Loader, key string, fallback T, fn func(string) (T, error)) T {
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
