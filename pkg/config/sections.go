package config

import (
	"errors"
	"fmt"
	"slices"
	"time"
)

const (
	envProduction  = "production"
	wildcardOrigin = "*"
)

type App struct {
	Name     string
	Env      string
	LogLevel string
}

func (a App) IsProduction() bool {
	return a.Env == envProduction
}

func LoadApp(l *Loader, defaultName string) App {
	return App{
		Name:     l.String("APP_NAME", defaultName),
		Env:      l.String("APP_ENV", "development"),
		LogLevel: l.String("LOG_LEVEL", "info"),
	}
}

type HTTP struct {
	Host            string
	Port            int
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	IdleTimeout     time.Duration
	ShutdownTimeout time.Duration
	// TrustedProxies may set X-Forwarded-For; empty means the client IP is the direct peer.
	TrustedProxies []string
}

func (h HTTP) Addr() string {
	return fmt.Sprintf("%s:%d", h.Host, h.Port)
}

func LoadHTTP(l *Loader) HTTP {
	return HTTP{
		Host:            l.String("HTTP_HOST", "0.0.0.0"),
		Port:            l.Int("HTTP_PORT", 8080),
		ReadTimeout:     l.Duration("HTTP_READ_TIMEOUT", 10*time.Second),
		WriteTimeout:    l.Duration("HTTP_WRITE_TIMEOUT", 15*time.Second),
		IdleTimeout:     l.Duration("HTTP_IDLE_TIMEOUT", 60*time.Second),
		ShutdownTimeout: l.Duration("HTTP_SHUTDOWN_TIMEOUT", 20*time.Second),
		TrustedProxies:  l.Strings("HTTP_TRUSTED_PROXIES", nil),
	}
}

type CORS struct {
	AllowedOrigins   []string
	AllowedMethods   []string
	AllowedHeaders   []string
	ExposedHeaders   []string
	AllowCredentials bool
	MaxAge           time.Duration
}

// Enabled reports whether any cross-origin client is allowed; with no origins the API is same-origin only.
func (c CORS) Enabled() bool {
	return len(c.AllowedOrigins) > 0
}

func (c CORS) AllowsAnyOrigin() bool {
	return slices.Contains(c.AllowedOrigins, wildcardOrigin)
}

func LoadCORS(l *Loader) CORS {
	c := CORS{
		AllowedOrigins:   l.Strings("CORS_ALLOWED_ORIGINS", nil),
		AllowedMethods:   l.Strings("CORS_ALLOWED_METHODS", []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}),
		AllowedHeaders:   l.Strings("CORS_ALLOWED_HEADERS", []string{"Origin", "Content-Type", "Accept", "Authorization"}),
		ExposedHeaders:   l.Strings("CORS_EXPOSED_HEADERS", []string{"Content-Length"}),
		AllowCredentials: l.Bool("CORS_ALLOW_CREDENTIALS", false),
		MaxAge:           l.Duration("CORS_MAX_AGE", 12*time.Hour),
	}
	if c.AllowCredentials && c.AllowsAnyOrigin() {
		l.Check(errors.New("config: CORS_ALLOWED_ORIGINS cannot be \"*\" when CORS_ALLOW_CREDENTIALS is true"))
	}
	return c
}

type Swagger struct {
	Enabled bool
}

func LoadSwagger(l *Loader, enabledByDefault bool) Swagger {
	return Swagger{Enabled: l.Bool("SWAGGER_ENABLED", enabledByDefault)}
}
