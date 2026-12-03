package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/farhapartex/utube/pkg/accesstoken"
	"github.com/farhapartex/utube/pkg/auth"
	"github.com/farhapartex/utube/pkg/closer"
	"github.com/farhapartex/utube/pkg/events"
	"github.com/farhapartex/utube/pkg/health"
	"github.com/farhapartex/utube/pkg/httpserver"
	"github.com/farhapartex/utube/pkg/kafka"
	"github.com/farhapartex/utube/pkg/logger"
	"github.com/farhapartex/utube/pkg/outbox"
	"github.com/farhapartex/utube/pkg/postgres"
	"github.com/farhapartex/utube/video/internal/config"
	"github.com/farhapartex/utube/video/internal/handler"
	"github.com/farhapartex/utube/video/internal/projector"
	"github.com/farhapartex/utube/video/internal/repository"
	"github.com/farhapartex/utube/video/internal/service"
	"github.com/farhapartex/utube/video/internal/store"
)

const (
	startupTimeout   = 10 * time.Second
	readinessTimeout = 2 * time.Second
)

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

	writeGorm, err := postgres.NewGORM(startupCtx, cfg.WriteDB, log.With("db", "write"))
	if err != nil {
		return err
	}
	defer closer.Close(log, "postgres write", func() error { return postgres.Close(writeGorm) })
	writeDB := store.WriteDB{DB: writeGorm}

	readGorm, err := postgres.NewGORM(startupCtx, cfg.ReadDB, log.With("db", "read"))
	if err != nil {
		return err
	}
	defer closer.Close(log, "postgres read", func() error { return postgres.Close(readGorm) })
	readDB := store.ReadDB{DB: readGorm}

	producer, err := kafka.NewProducer(startupCtx, cfg.Kafka)
	if err != nil {
		return err
	}
	defer closer.Close(log, "kafka producer", producer.Close)

	// core may start after video, so a failed first fetch is retried when the first token arrives
	keys := accesstoken.NewRemoteKeySet(cfg.JWKS, log)
	if err := keys.Refresh(startupCtx); err != nil {
		log.Warn("core signing keys not loaded yet, will retry on demand", "error", err)
	}
	requireAuth := auth.Required(accesstoken.NewKeySetVerifier(keys, cfg.AccessToken))

	channelService := service.NewChannelService(
		postgres.NewTxManager(writeDB.DB),
		repository.NewChannelRepository(writeDB),
		outbox.NewWriter(writeDB.DB, cfg.App.Name),
	)
	relay := outbox.NewRelay(writeDB.DB, producer, cfg.Outbox, log)

	catalog := projector.NewCatalog(repository.NewCatalogChannelRepository(readDB), log)
	catalogConsumer, err := kafka.NewConsumer(startupCtx, kafka.ConsumerConfig{
		Config: cfg.Kafka,
		Group:  cfg.Projector.Group,
		Topics: []string{events.TopicVideoChannels},
	}, kafka.RetryUntilDone(catalog.Handle, cfg.Projector.Retry, log), log)
	if err != nil {
		return err
	}
	defer closer.Close(log, "kafka catalog consumer", catalogConsumer.Close)

	healthHandler := health.NewHandler(log, readinessTimeout, map[string]health.CheckFunc{
		"postgres_write": func(ctx context.Context) error { return postgres.Ping(ctx, writeDB.DB) },
		"postgres_read":  func(ctx context.Context) error { return postgres.Ping(ctx, readDB.DB) },
		"kafka":          producer.Ping,
	})

	server, err := httpserver.New(httpserver.Config{
		HTTP:       cfg.HTTP,
		CORS:       cfg.CORS,
		Production: cfg.App.IsProduction(),
		Health:     healthHandler,
	}, log,
		handler.NewWhoAmIHandler(requireAuth),
		handler.NewChannelHandler(channelService, requireAuth, log),
	)
	if err != nil {
		return err
	}

	// the server, relay and projector stop together; if one fails, the others are stopped too
	group, groupCtx := errgroup.WithContext(ctx)
	group.Go(func() error { return server.Run(groupCtx) })
	group.Go(func() error { return relay.Run(groupCtx) })
	group.Go(func() error { return catalogConsumer.Run(groupCtx) })

	return group.Wait()
}
