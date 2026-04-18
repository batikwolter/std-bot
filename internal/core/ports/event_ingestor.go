package ports

import (
	"context"

	"github.com/yourorg/bot-platform-template/internal/transport/event"
)

// EventIngestor handles canonical inbound events.
type EventIngestor interface {
	Ingest(ctx context.Context, evt event.InboundEvent) error
}
