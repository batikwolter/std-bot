package execute_command

import (
	"context"
	"testing"

	"github.com/yourorg/bot-platform-template/internal/app/usecase/generate_invoice_document"
	"github.com/yourorg/bot-platform-template/internal/app/usecase/reply_message"
	"github.com/yourorg/bot-platform-template/internal/transport/event"
)

type fakeReplier struct {
	calls []reply_message.Request
}

func (f *fakeReplier) Execute(_ context.Context, req reply_message.Request) (reply_message.Response, error) {
	f.calls = append(f.calls, req)
	return reply_message.Response{}, nil
}

type fakeInvoiceGenerator struct{}

func (fakeInvoiceGenerator) Execute(_ context.Context, _ generate_invoice_document.Request) (generate_invoice_document.Response, error) {
	return generate_invoice_document.Response{}, nil
}

type noopLogger struct{}

func (noopLogger) Info(string, map[string]any)         {}
func (noopLogger) Debug(string, map[string]any)        {}
func (noopLogger) Error(string, error, map[string]any) {}

func TestExecutePingRepliesPong(t *testing.T) {
	replier := &fakeReplier{}
	h := NewHandler(replier, fakeInvoiceGenerator{}, noopLogger{})

	evt := event.InboundEvent{
		EventID:      "evt-1",
		AccountID:    "acc-1",
		Conversation: event.ConversationRef{ID: "chat-1"},
		Message:      &event.MessagePayload{ID: "msg-1", Text: "ping"},
	}

	resp, err := h.Execute(context.Background(), Request{Command: "ping", Event: evt})
	if err != nil {
		t.Fatalf("Execute error: %v", err)
	}
	if !resp.Handled {
		t.Fatalf("expected handled=true")
	}
	if len(replier.calls) != 1 {
		t.Fatalf("expected one replier call, got %d", len(replier.calls))
	}
	if replier.calls[0].Text != "pong" {
		t.Fatalf("expected pong reply, got %q", replier.calls[0].Text)
	}
}
