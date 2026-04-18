package continue_workflow

import (
	"context"
	"time"

	"github.com/yourorg/bot-platform-template/internal/core/ports"
)

type Handler struct {
	sessionStore ports.SessionStore
	logger       ports.Logger
}

type Request struct {
	ConversationID string
	Input          string
}

type Response struct {
	NewState string
}

func NewHandler(sessionStore ports.SessionStore, logger ports.Logger) *Handler {
	return &Handler{sessionStore: sessionStore, logger: logger}
}

func (h *Handler) Execute(ctx context.Context, req Request) (Response, error) {
	state, err := h.sessionStore.Get(ctx, req.ConversationID)
	if err != nil {
		return Response{}, err
	}
	state.Data["last_input"] = req.Input
	state.UpdatedAt = time.Now().UTC()
	if err := h.sessionStore.Save(ctx, state); err != nil {
		return Response{}, err
	}
	return Response{NewState: state.State}, nil
}
