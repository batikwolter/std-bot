package bootstrap

import (
	"context"
	"database/sql"
	"fmt"

	asynqlib "github.com/hibiken/asynq"
	"github.com/redis/go-redis/v9"
	"github.com/yourorg/bot-platform-template/internal/adapters/secondary/ai"
	"github.com/yourorg/bot-platform-template/internal/adapters/secondary/messaging/whatsapp/gowa"
	pgrepo "github.com/yourorg/bot-platform-template/internal/adapters/secondary/persistence/postgres"
	sqliterepo "github.com/yourorg/bot-platform-template/internal/adapters/secondary/persistence/sqlite"
	queueadapter "github.com/yourorg/bot-platform-template/internal/adapters/secondary/queue/asynq"
	"github.com/yourorg/bot-platform-template/internal/app/policy"
	"github.com/yourorg/bot-platform-template/internal/app/usecase/audit_event"
	"github.com/yourorg/bot-platform-template/internal/app/usecase/execute_command"
	"github.com/yourorg/bot-platform-template/internal/app/usecase/generate_invoice_document"
	"github.com/yourorg/bot-platform-template/internal/app/usecase/handle_fallback"
	"github.com/yourorg/bot-platform-template/internal/app/usecase/handle_message"
	"github.com/yourorg/bot-platform-template/internal/app/usecase/ingest_event"
	"github.com/yourorg/bot-platform-template/internal/app/usecase/ingest_message_received"
	"github.com/yourorg/bot-platform-template/internal/app/usecase/parse_command"
	"github.com/yourorg/bot-platform-template/internal/app/usecase/reply_message"
	"github.com/yourorg/bot-platform-template/internal/app/usecase/send_message"
	"github.com/yourorg/bot-platform-template/internal/core/ports"
	"github.com/yourorg/bot-platform-template/internal/platform/cache"
	"github.com/yourorg/bot-platform-template/internal/platform/config"
	"github.com/yourorg/bot-platform-template/internal/platform/db"
	"github.com/yourorg/bot-platform-template/internal/platform/observability"
)

type WorkerApp struct {
	Config   config.Config
	Logger   *observability.StdLogger
	DB       *sql.DB
	Redis    *redis.Client
	Consumer *queueadapter.Consumer
	AIClient *ai.Client
}

func NewWorkerApp(ctx context.Context) (*WorkerApp, error) {
	cfg := config.LoadFromEnv()
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	logger := observability.NewLogger(cfg.LogLevel)

	dbConn, err := db.Open(cfg)
	if err != nil {
		return nil, fmt.Errorf("bootstrap db: %w", err)
	}

	redisClient := cache.NewRedis(cfg.RedisAddr)
	if err := cache.Ping(ctx, redisClient); err != nil {
		logger.Error("redis ping failed", err, nil)
	}

	aiClient := ai.NewClient()
	_ = aiClient // TODO: integrate AI path into dedicated command/usecase.

	messageRepo, sessionStore, invoiceRepo, err := buildPersistence(cfg.DBBackend, dbConn)
	if err != nil {
		return nil, err
	}
	_ = sessionStore // TODO: wire into workflow/resolution use cases.

	gowaClient := gowa.NewClient(cfg.GOWABaseURL, cfg.GOWAAPIKey, cfg.GOWAUsername, cfg.GOWAPassword)
	messenger := gowa.NewSender(gowaClient, logger, gowa.SenderConfig{MessageEndpoint: cfg.GOWAMsgPath, FileEndpoint: cfg.GOWAFilePath})

	sendMessageUC := send_message.NewHandler(messenger, logger)
	replyMessageUC := reply_message.NewHandler(messenger, logger)
	parseCommandUC := parse_command.NewHandler()
	invoiceUC := generate_invoice_document.NewHandler(invoiceRepo, logger)
	executeCommandUC := execute_command.NewHandler(replyMessageUC, invoiceUC, logger)
	fallbackUC := handle_fallback.NewHandler(sendMessageUC, logger)
	handleMessageUC := handle_message.NewHandler(parseCommandUC, executeCommandUC, fallbackUC, logger)
	ingestMessageReceivedUC := ingest_message_received.NewHandler(handleMessageUC, logger)
	auditEventUC := audit_event.NewHandler(messageRepo, logger)
	authorizer := policy.NewAuthorizer()
	rateLimiter := policy.NewRateLimiter()
	ingestEventUC := ingest_event.NewHandler(authorizer, rateLimiter, ingestMessageReceivedUC, auditEventUC, logger)

	consumer := queueadapter.NewConsumer(asynqlib.RedisClientOpt{Addr: cfg.RedisAddr}, ingestEventUC, logger)

	return &WorkerApp{
		Config:   cfg,
		Logger:   logger,
		DB:       dbConn,
		Redis:    redisClient,
		Consumer: consumer,
		AIClient: aiClient,
	}, nil
}

func (a *WorkerApp) Shutdown() error {
	a.Consumer.Shutdown()
	var firstErr error
	if err := a.Redis.Close(); err != nil {
		firstErr = err
	}
	if err := a.DB.Close(); err != nil && firstErr == nil {
		firstErr = err
	}
	return firstErr
}

func buildPersistence(backend string, dbConn *sql.DB) (ports.MessageLogRepository, ports.SessionStore, ports.InvoiceRepository, error) {
	switch backend {
	case "postgres":
		return pgrepo.NewMessageLogRepository(dbConn), pgrepo.NewSessionStore(dbConn), pgrepo.NewInvoiceRepository(dbConn), nil
	case "sqlite":
		return sqliterepo.NewMessageLogRepository(dbConn), sqliterepo.NewSessionStore(dbConn), sqliterepo.NewInvoiceRepository(dbConn), nil
	default:
		return nil, nil, nil, fmt.Errorf("unsupported db backend: %s", backend)
	}
}
