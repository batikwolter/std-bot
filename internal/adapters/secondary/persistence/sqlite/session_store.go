package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/yourorg/bot-platform-template/internal/core/domain"
)

// SessionStore persists workflow state in SQLite.
type SessionStore struct {
	db *sql.DB
}

func NewSessionStore(db *sql.DB) *SessionStore {
	_ = ensureSchema(db)
	return &SessionStore{db: db}
}

func (s *SessionStore) Get(ctx context.Context, conversationID string) (domain.SessionState, error) {
	const q = `SELECT session_id, workflow, state, data_json, updated_at FROM sessions WHERE conversation_id = ?`
	var st domain.SessionState
	var dataRaw string
	var updatedAtRaw string
	if err := s.db.QueryRowContext(ctx, q, conversationID).Scan(&st.SessionID, &st.Workflow, &st.State, &dataRaw, &updatedAtRaw); err != nil {
		return domain.SessionState{}, err
	}
	st.ConversationID = conversationID
	if dataRaw == "" {
		st.Data = map[string]any{}
	} else if err := json.Unmarshal([]byte(dataRaw), &st.Data); err != nil {
		return domain.SessionState{}, err
	}
	if st.Data == nil {
		st.Data = map[string]any{}
	}
	if updatedAtRaw != "" {
		if ts, err := time.Parse(time.RFC3339Nano, updatedAtRaw); err == nil {
			st.UpdatedAt = ts
		}
	}
	return st, nil
}

func (s *SessionStore) Save(ctx context.Context, state domain.SessionState) error {
	if state.ConversationID == "" {
		return errors.New("conversation_id is required")
	}
	if state.Data == nil {
		state.Data = map[string]any{}
	}
	dataRaw, err := json.Marshal(state.Data)
	if err != nil {
		return err
	}
	const q = `
INSERT INTO sessions (conversation_id, session_id, workflow, state, data_json, updated_at)
VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT(conversation_id)
DO UPDATE SET session_id = excluded.session_id, workflow = excluded.workflow, state = excluded.state, data_json = excluded.data_json, updated_at = excluded.updated_at`
	_, err = s.db.ExecContext(ctx, q, state.ConversationID, state.SessionID, state.Workflow, state.State, string(dataRaw), state.UpdatedAt.UTC().Format(time.RFC3339Nano))
	return err
}

func (s *SessionStore) Delete(ctx context.Context, conversationID string) error {
	const q = `DELETE FROM sessions WHERE conversation_id = ?`
	_, err := s.db.ExecContext(ctx, q, conversationID)
	return err
}
