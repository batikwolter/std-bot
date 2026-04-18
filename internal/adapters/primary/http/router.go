package http

import (
	stdhttp "net/http"

	"github.com/yourorg/bot-platform-template/internal/adapters/primary/http/api"
	"github.com/yourorg/bot-platform-template/internal/adapters/primary/http/health"
	"github.com/yourorg/bot-platform-template/internal/adapters/primary/http/middleware"
	"github.com/yourorg/bot-platform-template/internal/adapters/primary/http/webhook"
	"github.com/yourorg/bot-platform-template/internal/core/ports"
)

type RouterDeps struct {
	Logger         ports.Logger
	WebhookHandler *webhook.WhatsAppHandler
	APIHandler     *api.InternalHandler
	HealthHandler  *health.Handler
}

func NewRouter(deps RouterDeps) stdhttp.Handler {
	mux := stdhttp.NewServeMux()

	mux.HandleFunc("GET /health/live", deps.HealthHandler.Live)
	mux.HandleFunc("GET /health/ready", deps.HealthHandler.Ready)
	mux.Handle("POST /webhook/whatsapp", deps.WebhookHandler)
	mux.HandleFunc("POST /api/v1/messages/send", deps.APIHandler.SendMessage)

	wrapped := middleware.Recovery(deps.Logger)(mux)
	wrapped = middleware.RequestID()(wrapped)
	wrapped = middleware.AccessLog(deps.Logger)(wrapped)
	return wrapped
}
