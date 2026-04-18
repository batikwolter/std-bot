package sync_delivery_status

import (
	"context"

	"github.com/yourorg/bot-platform-template/internal/core/ports"
)

type Handler struct {
	repo   ports.MessageLogRepository
	logger ports.Logger
}

type Request struct {
	MessageID string
	Status    string
}

type Response struct{}

func NewHandler(repo ports.MessageLogRepository, logger ports.Logger) *Handler {
	return &Handler{repo: repo, logger: logger}
}

func (h *Handler) Execute(ctx context.Context, req Request) (Response, error) {
	if err := h.repo.UpdateDeliveryStatus(ctx, req.MessageID, req.Status); err != nil {
		return Response{}, err
	}
	return Response{}, nil
}
