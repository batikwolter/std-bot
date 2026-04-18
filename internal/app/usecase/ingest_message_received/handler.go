package ingest_message_received

import (
	"context"

	"github.com/yourorg/bot-platform-template/internal/app/usecase/handle_message"
	"github.com/yourorg/bot-platform-template/internal/core/ports"
	"github.com/yourorg/bot-platform-template/internal/transport/event"
)

type messageHandler interface {
	Execute(ctx context.Context, req handle_message.Request) (handle_message.Response, error)
}

type Handler struct {
	handler messageHandler
	logger  ports.Logger
}

type Request struct {
	Event event.InboundEvent
}

type Response struct {
	Handled bool
}

func NewHandler(handler messageHandler, logger ports.Logger) *Handler {
	return &Handler{handler: handler, logger: logger}
}

func (h *Handler) Execute(ctx context.Context, req Request) (Response, error) {
	res, err := h.handler.Execute(ctx, handle_message.Request{Event: req.Event})
	if err != nil {
		h.logger.Error("ingest_message_received failed", err, map[string]any{"event_id": req.Event.EventID})
		return Response{}, err
	}
	return Response{Handled: res.Handled}, nil
}
