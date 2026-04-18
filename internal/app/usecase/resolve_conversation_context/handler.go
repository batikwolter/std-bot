package resolve_conversation_context

import (
	"context"

	"github.com/yourorg/bot-platform-template/internal/core/domain"
	"github.com/yourorg/bot-platform-template/internal/core/ports"
)

type Handler struct {
	logger ports.Logger
	store  ports.SessionStore
}

type Request struct {
	ConversationID string
}

type Response struct {
	Found bool
	Data  domain.SessionState
}

func NewHandler(store ports.SessionStore, logger ports.Logger) *Handler {
	return &Handler{store: store, logger: logger}
}

func (h *Handler) Execute(ctx context.Context, req Request) (Response, error) {
	state, err := h.store.Get(ctx, req.ConversationID)
	if err != nil {
		return Response{}, err
	}
	return Response{Found: true, Data: state}, nil
}
