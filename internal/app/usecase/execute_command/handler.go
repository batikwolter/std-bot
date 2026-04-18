package execute_command

import (
	"context"
	"strings"

	"github.com/yourorg/bot-platform-template/internal/app/usecase/reply_message"
	"github.com/yourorg/bot-platform-template/internal/core/ports"
	"github.com/yourorg/bot-platform-template/internal/transport/event"
)

type replier interface {
	Execute(ctx context.Context, req reply_message.Request) (reply_message.Response, error)
}

type Handler struct {
	replier replier
	logger  ports.Logger
}

type Request struct {
	Command string
	Args    []string
	Event   event.InboundEvent
}

type Response struct {
	Handled bool
}

func NewHandler(replier replier, logger ports.Logger) *Handler {
	return &Handler{replier: replier, logger: logger}
}

func (h *Handler) Execute(ctx context.Context, req Request) (Response, error) {
	switch strings.ToLower(req.Command) {
	case "ping":
		if req.Event.Message == nil {
			return Response{Handled: true}, nil
		}
		_, err := h.replier.Execute(ctx, reply_message.Request{
			AccountID:      req.Event.AccountID,
			ConversationID: req.Event.Conversation.ID,
			ReplyToID:      req.Event.Message.ID,
			Text:           "pong",
			Metadata:       map[string]any{"source": "execute_command.ping"},
		})
		if err != nil {
			h.logger.Error("execute_command ping failed", err, map[string]any{"event_id": req.Event.EventID})
			return Response{}, err
		}
		return Response{Handled: true}, nil
	default:
		return Response{Handled: false}, nil
	}
}
