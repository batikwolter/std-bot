package contract

import (
	"context"
	"testing"

	"github.com/yourorg/bot-platform-template/internal/core/ports"
	"github.com/yourorg/bot-platform-template/internal/transport/message"
)

type fakeMessenger struct{}

func (fakeMessenger) Send(context.Context, message.OutboundMessage) error          { return nil }
func (fakeMessenger) Reply(context.Context, string, message.OutboundMessage) error { return nil }
func (fakeMessenger) Capabilities(context.Context, string) (message.Capabilities, error) {
	return message.Capabilities{SupportsReply: true}, nil
}

func TestMessengerContractCompile(t *testing.T) {
	var m ports.Messenger = fakeMessenger{}
	caps, err := m.Capabilities(context.Background(), "acc")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !caps.SupportsReply {
		t.Fatalf("expected SupportsReply=true")
	}
}
