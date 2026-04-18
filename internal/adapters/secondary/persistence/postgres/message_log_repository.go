package postgres

import (
	"context"
	"database/sql"
	"sync"

	"github.com/yourorg/bot-platform-template/internal/core/domain"
)

// MessageLogRepository is in-memory stub over real Postgres boundary.
type MessageLogRepository struct {
	db      *sql.DB
	mu      sync.Mutex
	records []domain.MessageRecord
}

func NewMessageLogRepository(db *sql.DB) *MessageLogRepository {
	return &MessageLogRepository{db: db, records: make([]domain.MessageRecord, 0, 16)}
}

func (r *MessageLogRepository) SaveInbound(_ context.Context, record domain.MessageRecord) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.records = append(r.records, record)
	return nil
}

func (r *MessageLogRepository) SaveOutbound(_ context.Context, record domain.MessageRecord) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.records = append(r.records, record)
	return nil
}

func (r *MessageLogRepository) UpdateDeliveryStatus(_ context.Context, messageID string, status string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.records {
		if r.records[i].MessageID == messageID {
			r.records[i].Status = status
		}
	}
	return nil
}
