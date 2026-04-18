package dto

// SendMessageRequest is provider-facing request model for GOWA.
type SendMessageRequest struct {
	AccountID      string         `json:"account_id"`
	ConversationID string         `json:"conversation_id"`
	ReplyToID      string         `json:"reply_to_id,omitempty"`
	Text           string         `json:"text"`
	Metadata       map[string]any `json:"metadata,omitempty"`
}

type SendMessageResponse struct {
	MessageID string `json:"message_id"`
	Status    string `json:"status"`
}
