package ports

import (
	"context"

	"github.com/yourorg/bot-platform-template/internal/core/domain"
)

// SessionStore persists workflow state.
type SessionStore interface {
	Get(ctx context.Context, conversationID string) (domain.SessionState, error)
	Save(ctx context.Context, state domain.SessionState) error
	Delete(ctx context.Context, conversationID string) error
}
