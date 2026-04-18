package workflow

import (
	"context"
	"time"
)

// State is a transport-agnostic workflow snapshot.
type State struct {
	ConversationID string
	Name           string
	Step           string
	Data           map[string]any
	UpdatedAt      time.Time
}

// StateStore abstracts workflow persistence.
type StateStore interface {
	Get(ctx context.Context, conversationID string) (State, error)
	Save(ctx context.Context, state State) error
	Delete(ctx context.Context, conversationID string) error
}
