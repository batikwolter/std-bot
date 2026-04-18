package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/yourorg/bot-platform-template/internal/core/domain"
)

// MessageLogRepository persists message records in SQLite.
type MessageLogRepository struct {
	db *sql.DB
}

func NewMessageLogRepository(db *sql.DB) *MessageLogRepository {
	_ = ensureSchema(db)
	return &MessageLogRepository{db: db}
}

func (r *MessageLogRepository) SaveInbound(ctx context.Context, record domain.MessageRecord) error {
	return r.insert(ctx, record)
}

func (r *MessageLogRepository) SaveOutbound(ctx context.Context, record domain.MessageRecord) error {
	return r.insert(ctx, record)
}

func (r *MessageLogRepository) UpdateDeliveryStatus(ctx context.Context, messageID string, status string) error {
	const q = `UPDATE message_logs SET status = ? WHERE message_id = ?`
	_, err := r.db.ExecContext(ctx, q, status, messageID)
	return err
}

func (r *MessageLogRepository) insert(ctx context.Context, record domain.MessageRecord) error {
	if record.Metadata == nil {
		record.Metadata = map[string]any{}
	}
	metaRaw, err := json.Marshal(record.Metadata)
	if err != nil {
		return err
	}
	if record.OccurredAt.IsZero() {
		record.OccurredAt = time.Now().UTC()
	}
	const q = `
INSERT INTO message_logs (id, direction, platform, account_id, conversation_id, message_id, text, status, occurred_at, metadata_json)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id)
DO UPDATE SET direction = excluded.direction, platform = excluded.platform, account_id = excluded.account_id,
conversation_id = excluded.conversation_id, message_id = excluded.message_id, text = excluded.text,
status = excluded.status, occurred_at = excluded.occurred_at, metadata_json = excluded.metadata_json`
	_, err = r.db.ExecContext(ctx, q,
		record.ID,
		record.Direction,
		record.Platform,
		record.AccountID,
		record.ConversationID,
		record.MessageID,
		record.Text,
		record.Status,
		record.OccurredAt.UTC().Format(time.RFC3339Nano),
		string(metaRaw),
	)
	return err
}
