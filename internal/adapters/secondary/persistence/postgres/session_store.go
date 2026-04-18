package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/yourorg/bot-platform-template/internal/core/domain"
)

// SessionStore persists workflow state in Postgres.
type SessionStore struct {
	db *sql.DB
}

func NewSessionStore(db *sql.DB) *SessionStore {
	_ = ensureSchema(db)
	return &SessionStore{db: db}
}

func (s *SessionStore) Get(ctx context.Context, conversationID string) (domain.SessionState, error) {
	const q = `SELECT session_id, workflow, state, data_json, updated_at FROM sessions WHERE conversation_id = $1`
	var st domain.SessionState
	var dataRaw []byte
	if err := s.db.QueryRowContext(ctx, q, conversationID).Scan(&st.SessionID, &st.Workflow, &st.State, &dataRaw, &st.UpdatedAt); err != nil {
		return domain.SessionState{}, err
	}
	st.ConversationID = conversationID
	if len(dataRaw) == 0 {
		st.Data = map[string]any{}
		return st, nil
	}
	if err := json.Unmarshal(dataRaw, &st.Data); err != nil {
		return domain.SessionState{}, err
	}
	if st.Data == nil {
		st.Data = map[string]any{}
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
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (conversation_id)
DO UPDATE SET session_id = EXCLUDED.session_id, workflow = EXCLUDED.workflow, state = EXCLUDED.state, data_json = EXCLUDED.data_json, updated_at = EXCLUDED.updated_at`
	_, err = s.db.ExecContext(ctx, q, state.ConversationID, state.SessionID, state.Workflow, state.State, dataRaw, state.UpdatedAt)
	return err
}

func (s *SessionStore) Delete(ctx context.Context, conversationID string) error {
	const q = `DELETE FROM sessions WHERE conversation_id = $1`
	_, err := s.db.ExecContext(ctx, q, conversationID)
	return err
}
