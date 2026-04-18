package reply_message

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
	ReplyToID      string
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
		ReplyToMessage: req.ReplyToID,
		Text:           req.Text,
		Document:       req.Document,
		Metadata:       req.Metadata,
	}
	if err := h.messenger.Reply(ctx, req.ReplyToID, msg); err != nil {
		h.logger.Error("reply_message failed", err, map[string]any{"conversation_id": req.ConversationID})
		return Response{}, err
	}
	return Response{}, nil
}
