package send_notification

import (
	"context"

	"github.com/yourorg/bot-platform-template/internal/core/ports"
)

type sender interface {
	Execute(ctx context.Context, req SendRequest) (SendResponse, error)
}

type SendRequest struct {
	AccountID      string
	ConversationID string
	Text           string
	Metadata       map[string]any
}

type SendResponse struct{}

type Handler struct {
	sender sender
	logger ports.Logger
}

type Request struct {
	AccountID      string
	ConversationID string
	Text           string
}

type Response struct{}

func NewHandler(sender sender, logger ports.Logger) *Handler {
	return &Handler{sender: sender, logger: logger}
}

func (h *Handler) Execute(ctx context.Context, req Request) (Response, error) {
	_, err := h.sender.Execute(ctx, SendRequest{
		AccountID:      req.AccountID,
		ConversationID: req.ConversationID,
		Text:           req.Text,
		Metadata:       map[string]any{"type": "notification"},
	})
	if err != nil {
		return Response{}, err
	}
	return Response{}, nil
}
