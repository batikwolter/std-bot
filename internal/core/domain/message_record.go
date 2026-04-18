package domain

import "time"

// MessageRecord stores normalized inbound/outbound message history.
type MessageRecord struct {
	ID             string
	Direction      string
	Platform       string
	AccountID      string
	ConversationID string
	MessageID      string
	Text           string
	Status         string
	OccurredAt     time.Time
	Metadata       map[string]any
}
