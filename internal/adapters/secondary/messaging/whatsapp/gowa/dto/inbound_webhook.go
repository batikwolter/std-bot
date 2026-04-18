package dto

// WebhookPayload stays adapter-local. Never leak this DTO into app/core layers.
type WebhookPayload struct {
	EventID    string `json:"event_id"`
	EventType  string `json:"event_type"`
	AccountID  string `json:"account_id"`
	OccurredAt string `json:"occurred_at"`
	Sender     struct {
		ID     string `json:"id"`
		Handle string `json:"handle"`
	} `json:"sender"`
	Chat struct {
		ID       string `json:"id"`
		ThreadID string `json:"thread_id"`
	} `json:"chat"`
	Message struct {
		ID        string         `json:"id"`
		Text      string         `json:"text"`
		ReplyToID string         `json:"reply_to_id"`
		Metadata  map[string]any `json:"metadata"`
	} `json:"message"`
	Metadata map[string]any `json:"metadata"`
	RawRef   string         `json:"raw_ref"`
}
