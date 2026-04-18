package send_message

import (
	"context"

	"github.com/yourorg/bot-platform-template/internal/core/ports"
	"github.com/yourorg/bot-platform-template/internal/transport/message"
)

type Handler struct {
	messenger ports.Messenger
	logger    ports.Logger
}

type Request struct {
	AccountID      string
	ConversationID string
	Text           string
	Document       *message.Document
	Metadata       map[string]any
}

type Response struct{}

func NewHandler(messenger ports.Messenger, logger ports.Logger) *Handler {
	return &Handler{messenger: messenger, logger: logger}
}

func (h *Handler) Execute(ctx context.Context, req Request) (Response, error) {
	msg := message.OutboundMessage{
		AccountID:      req.AccountID,
		ConversationID: req.ConversationID,
		Text:           req.Text,
		Document:       req.Document,
		Metadata:       req.Metadata,
	}
	if err := h.messenger.Send(ctx, msg); err != nil {
		h.logger.Error("send_message failed", err, map[string]any{"conversation_id": req.ConversationID})
		return Response{}, err
	}
	return Response{}, nil
}
