package resume_workflow

import (
	"context"

	"github.com/yourorg/bot-platform-template/internal/core/ports"
)

type Handler struct {
	sessionStore ports.SessionStore
	logger       ports.Logger
}

type Request struct {
	ConversationID string
}

type Response struct {
	Workflow string
	State    string
}

func NewHandler(sessionStore ports.SessionStore, logger ports.Logger) *Handler {
	return &Handler{sessionStore: sessionStore, logger: logger}
}

func (h *Handler) Execute(ctx context.Context, req Request) (Response, error) {
	state, err := h.sessionStore.Get(ctx, req.ConversationID)
	if err != nil {
		return Response{}, err
	}
	return Response{Workflow: state.Workflow, State: state.State}, nil
}
