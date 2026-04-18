package ingest_event

import (
	"context"

	"github.com/yourorg/bot-platform-template/internal/app/shared"
	"github.com/yourorg/bot-platform-template/internal/app/usecase/audit_event"
	"github.com/yourorg/bot-platform-template/internal/app/usecase/ingest_message_received"
	"github.com/yourorg/bot-platform-template/internal/core/ports"
	"github.com/yourorg/bot-platform-template/internal/transport/event"
)

type authorizer interface {
	AllowEvent(evt event.InboundEvent) bool
}

type limiter interface {
	AllowEvent(evt event.InboundEvent) bool
}

type messageIngestor interface {
	Execute(ctx context.Context, req ingest_message_received.Request) (ingest_message_received.Response, error)
}

type auditor interface {
	Execute(ctx context.Context, req audit_event.Request) (audit_event.Response, error)
}

// Handler orchestrates canonical inbound event processing in worker.
type Handler struct {
	authorizer      authorizer
	rateLimiter     limiter
	messageIngestor messageIngestor
	auditor         auditor
	logger          ports.Logger
}

func NewHandler(authorizer authorizer, rateLimiter limiter, messageIngestor messageIngestor, auditor auditor, logger ports.Logger) *Handler {
	return &Handler{
		authorizer:      authorizer,
		rateLimiter:     rateLimiter,
		messageIngestor: messageIngestor,
		auditor:         auditor,
		logger:          logger,
	}
}

// Ingest implements core EventIngestor port.
func (h *Handler) Ingest(ctx context.Context, evt event.InboundEvent) error {
	if !h.authorizer.AllowEvent(evt) {
		return shared.ErrUnauthorized
	}
	if !h.rateLimiter.AllowEvent(evt) {
		return shared.ErrRateLimited
	}

	if _, err := h.auditor.Execute(ctx, audit_event.Request{Event: evt}); err != nil {
		return err
	}

	switch evt.EventType {
	case event.TypeMessageReceived:
		_, err := h.messageIngestor.Execute(ctx, ingest_message_received.Request{Event: evt})
		return err
	case event.TypeDeliveryStatus:
		h.logger.Debug("delivery status event stub", map[string]any{"event_id": evt.EventID})
		return nil
	default:
		return shared.ErrUnsupportedEvent
	}
}
