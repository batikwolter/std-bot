package start_workflow

import (
	"context"
	"time"

	"github.com/yourorg/bot-platform-template/internal/core/domain"
	"github.com/yourorg/bot-platform-template/internal/core/ports"
)

type Handler struct {
	sessionStore ports.SessionStore
	logger       ports.Logger
}

type Request struct {
	ConversationID string
	Workflow       string
	InitialState   string
}

type Response struct{}

func NewHandler(sessionStore ports.SessionStore, logger ports.Logger) *Handler {
	return &Handler{sessionStore: sessionStore, logger: logger}
}

func (h *Handler) Execute(ctx context.Context, req Request) (Response, error) {
	state := domain.SessionState{
		SessionID:      req.ConversationID,
		ConversationID: req.ConversationID,
		Workflow:       req.Workflow,
		State:          req.InitialState,
		Data:           map[string]any{},
		UpdatedAt:      time.Now().UTC(),
	}
	if err := h.sessionStore.Save(ctx, state); err != nil {
		return Response{}, err
	}
	return Response{}, nil
}
