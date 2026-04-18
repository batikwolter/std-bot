package ports

import (
	"context"

	"github.com/yourorg/bot-platform-template/internal/transport/message"
)

// Messenger sends canonical outbound messages.
type Messenger interface {
	Send(ctx context.Context, msg message.OutboundMessage) error
	Reply(ctx context.Context, inReplyTo string, msg message.OutboundMessage) error
	Capabilities(ctx context.Context, accountID string) (message.Capabilities, error)
}
