package handle_message

import (
	"context"

	"github.com/yourorg/bot-platform-template/internal/app/usecase/execute_command"
	"github.com/yourorg/bot-platform-template/internal/app/usecase/handle_fallback"
	"github.com/yourorg/bot-platform-template/internal/app/usecase/parse_command"
	"github.com/yourorg/bot-platform-template/internal/core/ports"
	"github.com/yourorg/bot-platform-template/internal/transport/event"
)

type parser interface {
	Execute(req parse_command.Request) (parse_command.Response, error)
}

type executor interface {
	Execute(ctx context.Context, req execute_command.Request) (execute_command.Response, error)
}

type fallback interface {
	Execute(ctx context.Context, req handle_fallback.Request) (handle_fallback.Response, error)
}

type Handler struct {
	parser   parser
	executor executor
	fallback fallback
	logger   ports.Logger
}

type Request struct {
	Event event.InboundEvent
}

type Response struct {
	Handled bool
}

func NewHandler(parser parser, executor executor, fallback fallback, logger ports.Logger) *Handler {
	return &Handler{parser: parser, executor: executor, fallback: fallback, logger: logger}
}

func (h *Handler) Execute(ctx context.Context, req Request) (Response, error) {
	if req.Event.Message == nil {
		return Response{Handled: false}, nil
	}

	parsed, err := h.parser.Execute(parse_command.Request{Text: req.Event.Message.Text})
	if err != nil {
		h.logger.Error("parse_command failed", err, map[string]any{"event_id": req.Event.EventID})
		return Response{}, err
	}

	if parsed.IsCommand {
		res, execErr := h.executor.Execute(ctx, execute_command.Request{
			Command: parsed.Command,
			Args:    parsed.Args,
			Event:   req.Event,
		})
		if execErr != nil {
			return Response{}, execErr
		}
		if res.Handled {
			return Response{Handled: true}, nil
		}
	}

	fallResp, fallErr := h.fallback.Execute(ctx, handle_fallback.Request{Event: req.Event})
	if fallErr != nil {
		return Response{}, fallErr
	}
	return Response{Handled: fallResp.Handled}, nil
}
