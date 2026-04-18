package postgres

import (
	"context"
	"database/sql"
	"errors"
	"sync"

	"github.com/yourorg/bot-platform-template/internal/core/domain"
)

// SessionStore is a starter impl; swap in SQL queries when schema is ready.
type SessionStore struct {
	db    *sql.DB
	mu    sync.RWMutex
	cache map[string]domain.SessionState
}

func NewSessionStore(db *sql.DB) *SessionStore {
	return &SessionStore{db: db, cache: map[string]domain.SessionState{}}
}

func (s *SessionStore) Get(_ context.Context, conversationID string) (domain.SessionState, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	st, ok := s.cache[conversationID]
	if !ok {
		return domain.SessionState{}, sql.ErrNoRows
	}
	return st, nil
}

func (s *SessionStore) Save(_ context.Context, state domain.SessionState) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if state.Data == nil {
		state.Data = map[string]any{}
	}
	s.cache[state.ConversationID] = state
	return nil
}

func (s *SessionStore) Delete(_ context.Context, conversationID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.cache[conversationID]; !ok {
		return errors.New("session not found")
	}
	delete(s.cache, conversationID)
	return nil
}
