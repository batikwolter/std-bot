package ports

import "context"

// AIClient wraps optional AI interactions.
type AIClient interface {
	GenerateText(ctx context.Context, prompt string, metadata map[string]any) (string, error)
}
