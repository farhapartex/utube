package main

import (
	"context"
	"crypto/ed25519"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/sync/errgroup"

	_ "github.com/farhapartex/utube/core/docs"
	"github.com/farhapartex/utube/core/internal/config"
	"github.com/farhapartex/utube/core/internal/handler"
	"github.com/farhapartex/utube/core/internal/repository"
	"github.com/farhapartex/utube/core/internal/service"
	"github.com/farhapartex/utube/pkg/accesstoken"
	"github.com/farhapartex/utube/pkg/auth"
	"github.com/farhapartex/utube/pkg/closer"
	"github.com/farhapartex/utube/pkg/events"
	"github.com/farhapartex/utube/pkg/health"
	"github.com/farhapartex/utube/pkg/httpserver"
	"github.com/farhapartex/utube/pkg/kafka"
	"github.com/farhapartex/utube/pkg/logger"
	"github.com/farhapartex/utube/pkg/outbox"
	"github.com/farhapartex/utube/pkg/password"
	"github.com/farhapartex/utube/pkg/postgres"
	"github.com/farhapartex/utube/pkg/ratelimit"
	"github.com/farhapartex/utube/pkg/redis"
)

const (
	startupTimeout   = 10 * time.Second
	readinessTimeout = 2 * time.Second
)

// @title						U-tube Core API
// @version					1.0
// @description				Core service of the U-tube video sharing platform.
// @BasePath					/api/v1
//
// @securityDefinitions.apikey	BearerAuth
// @in							header
// @name						Authorization
// @description				Access token from login, as "Bearer <token>".
func main() {
	if err := run(); err != nil {
		slog.Error("application terminated", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	log := logger.New(cfg.App.LogLevel, cfg.App.IsProduction()).With("service", cfg.App.Name)
	slog.SetDefault(log)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	startupCtx, cancelStartup := context.WithTimeout(ctx, startupTimeout)
	defer cancelStartup()

	db, err := postgres.NewGORM(startupCtx, cfg.Postgres, log)
	if err != nil {
		return err
	}
	defer closer.Close(log, "postgres", func() error { return postgres.Close(db) })

	rdb, err := redis.New(startupCtx, cfg.Redis)
	if err != nil {
		return err
	}
	defer closer.Close(log, "redis", rdb.Close)

	producer, err := kafka.NewProducer(startupCtx, cfg.Kafka)
	if err != nil {
		return err
	}
	defer closer.Close(log, "kafka", producer.Close)

	publisher := events.NewPublisher(producer, cfg.App.Name)
	notificationService := service.NewNotificationService(publisher)

	authService := service.NewAuthService(
		postgres.NewTxManager(db),
		repository.NewUserRepository(db),
		repository.NewEmailVerificationTokenRepository(db),
		outbox.NewWriter(db, cfg.App.Name),
		password.NewHasher(password.DefaultParams),
		cfg.Auth,
	)
	sessionService, err := service.NewSessionService(
		postgres.NewTxManager(db),
		repository.NewUserRepository(db),
		repository.NewAuthSessionRepository(db),
		repository.NewRefreshTokenRepository(db),
		password.NewHasher(password.DefaultParams),
		accesstoken.NewIssuer(cfg.JWT.SigningKey, cfg.JWT.AccessToken),
		outbox.NewWriter(db, cfg.App.Name),
		cfg.Session,
	)
	if err != nil {
		return err
	}

	publicKey := cfg.JWT.SigningKey.Public().(ed25519.PublicKey)
	verifier := accesstoken.NewVerifier(publicKey, cfg.JWT.AccessToken)
	jwksHandler, err := handler.NewJWKSHandler(publicKey)
	if err != nil {
		return err
	}

	relay := outbox.NewRelay(db, producer, cfg.Outbox, log)

	healthHandler := health.NewHandler(log, readinessTimeout, map[string]health.CheckFunc{
		"postgres": func(ctx context.Context) error { return postgres.Ping(ctx, db) },
		"redis":    func(ctx context.Context) error { return rdb.Ping(ctx).Err() },
		"kafka":    producer.Ping,
	})

	limiter := ratelimit.NewLimiter(ratelimit.NewRedisStore(rdb), log)
	limits := cfg.RateLimits

	server, err := httpserver.New(httpserver.Config{
		HTTP:          cfg.HTTP,
		CORS:          cfg.CORS,
		Swagger:       cfg.Swagger,
		Production:    cfg.App.IsProduction(),
		Health:        healthHandler,
		Root:          []httpserver.Registrar{jwksHandler},
		APIMiddleware: []gin.HandlerFunc{limiter.Limit(limits.Default, ratelimit.ByIP)},
	}, log,
		handler.NewAuthHandler(authService, sessionService, handler.AuthLimits{
			Signup:   limiter.Limit(limits.Signup, ratelimit.ByIP),
			Activate: limiter.Limit(limits.Activate, ratelimit.ByIP),
			Login:    limiter.Limit(limits.Login, ratelimit.ByIP),
			Refresh:  limiter.Limit(limits.Refresh, ratelimit.ByIP),
			Logout:   limiter.Limit(limits.Logout, ratelimit.ByIP),
		}, auth.Required(verifier), log),
		handler.NewNotificationHandler(notificationService, log),
	)
	if err != nil {
		return err
	}

	// the HTTP server and the outbox relay run together; if either fails, the other is stopped too
	group, groupCtx := errgroup.WithContext(ctx)
	group.Go(func() error { return server.Run(groupCtx) })
	group.Go(func() error { return relay.Run(groupCtx) })

	return group.Wait()
}
