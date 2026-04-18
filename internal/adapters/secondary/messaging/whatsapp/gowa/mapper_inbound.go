package gowa

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/yourorg/bot-platform-template/internal/adapters/secondary/messaging/whatsapp/gowa/dto"
	"github.com/yourorg/bot-platform-template/internal/transport/event"
)

// MapInboundWebhookJSON decodes provider payload inside gowa boundary, then maps to canonical event.
func MapInboundWebhookJSON(raw []byte) (event.InboundEvent, error) {
	var payload dto.WebhookPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		return event.InboundEvent{}, fmt.Errorf("decode gowa webhook: %w", err)
	}
	return MapInboundWebhook(payload)
}

// MapInboundWebhook is anti-corruption boundary: GOWA DTO -> canonical inbound event.
func MapInboundWebhook(in dto.WebhookPayload) (event.InboundEvent, error) {
	if in.AccountID == "" {
		return event.InboundEvent{}, fmt.Errorf("missing account_id")
	}

	occurredAt := time.Now().UTC()
	if in.OccurredAt != "" {
		parsed, err := time.Parse(time.RFC3339, in.OccurredAt)
		if err == nil {
			occurredAt = parsed
		}
	}

	eventType := event.TypeMessageReceived
	if in.EventType == string(event.TypeDeliveryStatus) {
		eventType = event.TypeDeliveryStatus
	}

	evt := event.InboundEvent{
		EventID:       in.EventID,
		Platform:      event.PlatformWhatsApp,
		AccountID:     in.AccountID,
		TenantID:      "",
		EventType:     eventType,
		OccurredAt:    occurredAt,
		Actor:         event.ActorRef{ID: in.Sender.ID, Handle: in.Sender.Handle, Metadata: map[string]any{}},
		Conversation:  event.ConversationRef{ID: in.Chat.ID, ThreadID: in.Chat.ThreadID, Metadata: map[string]any{}},
		Metadata:      in.Metadata,
		RawReference:  in.RawRef,
		ProviderEvent: in.EventType,
	}
	if in.Message.ID != "" || in.Message.Text != "" {
		evt.Message = &event.MessagePayload{
			ID:        in.Message.ID,
			Text:      in.Message.Text,
			ReplyToID: in.Message.ReplyToID,
			Metadata:  in.Message.Metadata,
		}
	}
	return evt, nil
}
