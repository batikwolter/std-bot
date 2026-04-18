package audit_event

import (
	"context"

	"github.com/yourorg/bot-platform-template/internal/core/domain"
	"github.com/yourorg/bot-platform-template/internal/core/ports"
	"github.com/yourorg/bot-platform-template/internal/transport/event"
)

type Handler struct {
	repo   ports.MessageLogRepository
	logger ports.Logger
}

type Request struct {
	Event event.InboundEvent
}

type Response struct{}

func NewHandler(repo ports.MessageLogRepository, logger ports.Logger) *Handler {
	return &Handler{repo: repo, logger: logger}
}

func (h *Handler) Execute(ctx context.Context, req Request) (Response, error) {
	if req.Event.Message == nil {
		return Response{}, nil
	}
	record := domain.MessageRecord{
		ID:             req.Event.EventID,
		Direction:      "inbound",
		Platform:       string(req.Event.Platform),
		AccountID:      req.Event.AccountID,
		ConversationID: req.Event.Conversation.ID,
		MessageID:      req.Event.Message.ID,
		Text:           req.Event.Message.Text,
		Status:         "received",
		OccurredAt:     req.Event.OccurredAt,
		Metadata:       req.Event.Metadata,
	}
	if err := h.repo.SaveInbound(ctx, record); err != nil {
		return Response{}, err
	}
	return Response{}, nil
}
