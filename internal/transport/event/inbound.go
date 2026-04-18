package event

import "time"

// Type identifies canonical inbound event types.
type Type string

const (
	TypeMessageReceived Type = "message.received"
	TypeDeliveryStatus  Type = "message.delivery_status"
)

// Platform identifies a transport provider without coupling app logic to provider DTOs.
type Platform string

const (
	PlatformWhatsApp Platform = "whatsapp"
	PlatformDiscord  Platform = "discord"
	PlatformUnknown  Platform = "unknown"
)

// ActorRef is canonical actor identity.
type ActorRef struct {
	ID       string
	Handle   string
	Metadata map[string]any
}

// ConversationRef is canonical conversation identity.
type ConversationRef struct {
	ID       string
	ThreadID string
	Metadata map[string]any
}

// MessagePayload normalizes common inbound message fields.
type MessagePayload struct {
	ID          string
	Text        string
	ReplyToID   string
	Attachments []string
	Mentions    []string
	Metadata    map[string]any
}

// InboundEvent is the canonical event contract used inside the platform.
type InboundEvent struct {
	EventID       string
	Platform      Platform
	AccountID     string
	TenantID      string
	EventType     Type
	OccurredAt    time.Time
	Actor         ActorRef
	Conversation  ConversationRef
	Message       *MessagePayload
	Metadata      map[string]any
	RawReference  string
	ProviderEvent string
}
