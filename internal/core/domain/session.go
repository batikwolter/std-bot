package domain

import "time"

// SessionState stores workflow/conversation progress.
type SessionState struct {
	SessionID      string
	ConversationID string
	Workflow       string
	State          string
	Data           map[string]any
	UpdatedAt      time.Time
}
