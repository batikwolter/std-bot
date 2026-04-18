package handle_fallback

import (
	"context"

	"github.com/yourorg/bot-platform-template/internal/app/usecase/send_message"
	"github.com/yourorg/bot-platform-template/internal/core/ports"
	"github.com/yourorg/bot-platform-template/internal/transport/event"
)

type sender interface {
	Execute(ctx context.Context, req send_message.Request) (send_message.Response, error)
}

type Handler struct {
	sender sender
	logger ports.Logger
}

type Request struct {
	Event event.InboundEvent
}

type Response struct {
	Handled bool
}

func NewHandler(sender sender, logger ports.Logger) *Handler {
	return &Handler{sender: sender, logger: logger}
}

func (h *Handler) Execute(ctx context.Context, req Request) (Response, error) {
	if req.Event.Message == nil {
		return Response{Handled: false}, nil
	}
	_, err := h.sender.Execute(ctx, send_message.Request{
		AccountID:      req.Event.AccountID,
		ConversationID: req.Event.Conversation.ID,
		Text:           "Command not recognized yet.",
		Metadata:       map[string]any{"source": "handle_fallback"},
	})
	if err != nil {
		h.logger.Error("handle_fallback failed", err, map[string]any{"event_id": req.Event.EventID})
		return Response{}, err
	}
	return Response{Handled: true}, nil
}
