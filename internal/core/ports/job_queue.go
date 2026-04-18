package ports

import (
	"context"

	"github.com/yourorg/bot-platform-template/internal/transport/event"
)

// JobQueue enqueues async processing work.
type JobQueue interface {
	EnqueueInboundEvent(ctx context.Context, evt event.InboundEvent) error
}
