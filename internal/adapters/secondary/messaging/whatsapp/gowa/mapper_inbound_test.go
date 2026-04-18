package gowa

import (
	"testing"

	"github.com/yourorg/bot-platform-template/internal/adapters/secondary/messaging/whatsapp/gowa/dto"
	"github.com/yourorg/bot-platform-template/internal/transport/event"
)

func TestMapInboundWebhook_MessageReceived(t *testing.T) {
	payload := dto.WebhookPayload{
		EventID:    "evt-1",
		EventType:  "message.received",
		AccountID:  "acc-1",
		OccurredAt: "2026-01-01T00:00:00Z",
		Metadata:   map[string]any{"provider": "gowa"},
		RawRef:     "raw-1",
	}
	payload.Sender.ID = "user-1"
	payload.Sender.Handle = "user"
	payload.Chat.ID = "chat-1"
	payload.Chat.ThreadID = "thread-1"
	payload.Message.ID = "msg-1"
	payload.Message.Text = "ping"

	evt, err := MapInboundWebhook(payload)
	if err != nil {
		t.Fatalf("MapInboundWebhook error: %v", err)
	}
	if evt.Platform != event.PlatformWhatsApp {
		t.Fatalf("unexpected platform: %s", evt.Platform)
	}
	if evt.EventType != event.TypeMessageReceived {
		t.Fatalf("unexpected event type: %s", evt.EventType)
	}
	if evt.Message == nil || evt.Message.Text != "ping" {
		t.Fatalf("message mapping failed: %#v", evt.Message)
	}
}
