package bootstrap

import (
	"context"
	"database/sql"
	"fmt"
	stdhttp "net/http"

	asynqlib "github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
	primaryhttp "github.com/yourorg/bot-platform-template/internal/adapters/primary/http"
	"github.com/yourorg/bot-platform-template/internal/adapters/primary/http/api"
	"github.com/yourorg/bot-platform-template/internal/adapters/primary/http/health"
	"github.com/yourorg/bot-platform-template/internal/adapters/primary/http/webhook"
	queueadapter "github.com/yourorg/bot-platform-template/internal/adapters/secondary/queue/asynq"
	"github.com/yourorg/bot-platform-template/internal/platform/cache"
	"github.com/yourorg/bot-platform-template/internal/platform/config"
	"github.com/yourorg/bot-platform-template/internal/platform/db"
	"github.com/yourorg/bot-platform-template/internal/platform/observability"
)

type ServerApp struct {
	Config    config.Config
	Logger    *observability.StdLogger
	HTTP      *stdhttp.Server
	DB        *sql.DB
	Redis     *redis.Client
	QueueProd *queueadapter.Producer
}

func NewServerApp(ctx context.Context) (*ServerApp, error) {
	cfg := config.LoadFromEnv()
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	logger := observability.NewLogger(cfg.LogLevel)

	dbConn, err := db.NewPostgres(cfg.PostgresDSN)
	if err != nil {
		return nil, fmt.Errorf("bootstrap db: %w", err)
	}

	redisClient := cache.NewRedis(cfg.RedisAddr)
	if err := cache.Ping(ctx, redisClient); err != nil {
		logger.Error("redis ping failed", err, nil)
	}

	producer := queueadapter.NewProducer(asynqlib.RedisClientOpt{Addr: cfg.RedisAddr}, cfg.QueueName)

	webhookHandler := webhook.NewWhatsAppHandler(producer, logger)
	apiHandler := api.NewInternalHandler(logger)
	healthHandler := health.NewHandler()
	router := primaryhttp.NewRouter(primaryhttp.RouterDeps{
		Logger:         logger,
		WebhookHandler: webhookHandler,
		APIHandler:     apiHandler,
		HealthHandler:  healthHandler,
	})

	srv := &stdhttp.Server{
		Addr:    cfg.HTTPAddr,
		Handler: router,
	}

	return &ServerApp{
		Config:    cfg,
		Logger:    logger,
		HTTP:      srv,
		DB:        dbConn,
		Redis:     redisClient,
		QueueProd: producer,
	}, nil
}

func (a *ServerApp) Shutdown(ctx context.Context) error {
	var firstErr error
	if err := a.HTTP.Shutdown(ctx); err != nil {
		firstErr = err
	}
	if err := a.QueueProd.Close(); err != nil && firstErr == nil {
		firstErr = err
	}
	if err := a.Redis.Close(); err != nil && firstErr == nil {
		firstErr = err
	}
	if err := a.DB.Close(); err != nil && firstErr == nil {
		firstErr = err
	}
	return firstErr
}
