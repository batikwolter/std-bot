package postgres

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/yourorg/bot-platform-template/internal/core/domain"
)

// MessageLogRepository persists message records in Postgres.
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
	const q = `UPDATE message_logs SET status = $1 WHERE message_id = $2`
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
	const q = `
INSERT INTO message_logs (id, direction, platform, account_id, conversation_id, message_id, text, status, occurred_at, metadata_json)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
ON CONFLICT (id)
DO UPDATE SET direction = EXCLUDED.direction, platform = EXCLUDED.platform, account_id = EXCLUDED.account_id,
conversation_id = EXCLUDED.conversation_id, message_id = EXCLUDED.message_id, text = EXCLUDED.text,
status = EXCLUDED.status, occurred_at = EXCLUDED.occurred_at, metadata_json = EXCLUDED.metadata_json`
	_, err = r.db.ExecContext(ctx, q,
		record.ID,
		record.Direction,
		record.Platform,
		record.AccountID,
		record.ConversationID,
		record.MessageID,
		record.Text,
		record.Status,
		record.OccurredAt,
		metaRaw,
	)
	return err
}
