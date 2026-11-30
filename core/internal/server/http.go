package server

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/farhapartex/utube/core/docs"
	"github.com/farhapartex/utube/core/internal/config"
	"github.com/farhapartex/utube/core/internal/middleware"
)

const apiV1Prefix = "/api/v1"

type Registrar interface {
	Register(r gin.IRouter)
}

type HTTPServer struct {
	srv *http.Server
	log *slog.Logger
}

func NewHTTPServer(cfg *config.Config, log *slog.Logger, registrars ...Registrar) (*HTTPServer, error) {
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	engine := gin.New()
	engine.Use(gin.Recovery())

	if cfg.CORS.Enabled() {
		corsMiddleware, err := middleware.CORS(cfg.CORS)
		if err != nil {
			return nil, err
		}
		engine.Use(corsMiddleware)
		log.Info("cors enabled", "origins", cfg.CORS.AllowedOrigins)
	}

	if cfg.Swagger.Enabled {
		engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	v1 := engine.Group(apiV1Prefix)
	for _, r := range registrars {
		r.Register(v1)
	}

	return &HTTPServer{
		srv: &http.Server{
			Addr:         cfg.HTTP.Addr(),
			Handler:      engine,
			ReadTimeout:  cfg.HTTP.ReadTimeout,
			WriteTimeout: cfg.HTTP.WriteTimeout,
			IdleTimeout:  cfg.HTTP.IdleTimeout,
		},
		log: log,
	}, nil
}

func (s *HTTPServer) Start() error {
	s.log.Info("http server starting", "addr", s.srv.Addr)
	if err := s.srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func (s *HTTPServer) Shutdown(ctx context.Context) error {
	s.log.Info("http server shutting down")
	return s.srv.Shutdown(ctx)
}
