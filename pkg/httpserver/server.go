package httpserver

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/farhapartex/utube/pkg/config"
)

const DefaultBasePath = "/api/v1"

// Registrar is implemented by handlers that mount their routes under the API base path.
type Registrar interface {
	Register(r gin.IRouter)
}

type Config struct {
	HTTP       config.HTTP
	CORS       config.CORS
	Swagger    config.Swagger
	Production bool
	BasePath   string
	// Health is mounted without APIMiddleware so probes are never rate limited or authenticated.
	Health Registrar
	// APIMiddleware runs for every route registered through the registrars, e.g. a default rate limit.
	APIMiddleware []gin.HandlerFunc
	// Root is mounted at the server root without APIMiddleware, for paths fixed by standards such as
	// /.well-known/jwks.json.
	Root []Registrar
}

type Server struct {
	srv             *http.Server
	shutdownTimeout time.Duration
	log             *slog.Logger
}

func New(cfg Config, log *slog.Logger, registrars ...Registrar) (*Server, error) {
	if cfg.Production {
		gin.SetMode(gin.ReleaseMode)
	}

	engine := gin.New()
	engine.Use(gin.Recovery())

	// without this gin trusts every proxy, letting any client spoof its IP via X-Forwarded-For
	if err := engine.SetTrustedProxies(cfg.HTTP.TrustedProxies); err != nil {
		return nil, fmt.Errorf("httpserver: trusted proxies: %w", err)
	}

	if cfg.CORS.Enabled() {
		corsMiddleware, err := newCORS(cfg.CORS)
		if err != nil {
			return nil, err
		}
		engine.Use(corsMiddleware)
		log.Info("cors enabled", "origins", cfg.CORS.AllowedOrigins)
	}

	// the service must blank-import its generated docs package for this route to serve a spec
	if cfg.Swagger.Enabled {
		engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	for _, r := range cfg.Root {
		r.Register(engine)
	}

	basePath := cfg.BasePath
	if basePath == "" {
		basePath = DefaultBasePath
	}
	base := engine.Group(basePath)
	if cfg.Health != nil {
		cfg.Health.Register(base)
	}

	api := base.Group("", cfg.APIMiddleware...)
	for _, r := range registrars {
		r.Register(api)
	}

	return &Server{
		srv: &http.Server{
			Addr:         cfg.HTTP.Addr(),
			Handler:      engine,
			ReadTimeout:  cfg.HTTP.ReadTimeout,
			WriteTimeout: cfg.HTTP.WriteTimeout,
			IdleTimeout:  cfg.HTTP.IdleTimeout,
		},
		shutdownTimeout: cfg.HTTP.ShutdownTimeout,
		log:             log,
	}, nil
}

// Run serves until ctx is cancelled, then shuts down gracefully within the configured timeout.
func (s *Server) Run(ctx context.Context) error {
	errCh := make(chan error, 1)

	go func() {
		s.log.Info("http server starting", "addr", s.srv.Addr)
		if err := s.srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), s.shutdownTimeout)
	defer cancel()

	s.log.Info("http server shutting down")
	return s.srv.Shutdown(shutdownCtx)
}
