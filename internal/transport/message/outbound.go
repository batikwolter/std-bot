package message

// Attachment represents media references in canonical outbound messages.
type Attachment struct {
	Type string
	URL  string
}

// Action is a placeholder for richer interactive payloads.
type Action struct {
	Kind     string
	Label    string
	Metadata map[string]any
}

// OutboundMessage is canonical outbound message contract.
type OutboundMessage struct {
	AccountID       string
	ConversationID  string
	ReplyToMessage  string
	Text            string
	Attachments     []Attachment
	Mentions        []string
	Actions         []Action
	Metadata        map[string]any
	ProviderAccount string
}
