package sqlite

import (
	"context"
	"database/sql"
	"time"

	"github.com/yourorg/bot-platform-template/internal/core/domain"
)

// InvoiceRepository persists generated invoices in SQLite.
type InvoiceRepository struct {
	db *sql.DB
}

func NewInvoiceRepository(db *sql.DB) *InvoiceRepository {
	_ = ensureSchema(db)
	return &InvoiceRepository{db: db}
}

func (r *InvoiceRepository) Save(ctx context.Context, invoice domain.InvoiceRecord) error {
	const q = `
INSERT INTO invoices (id, account_id, conversation_id, customer_name, item_name, quantity, unit_price, total_amount, currency, pdf_data, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	createdAt := invoice.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	_, err := r.db.ExecContext(ctx, q,
		invoice.ID,
		invoice.AccountID,
		invoice.ConversationID,
		invoice.CustomerName,
		invoice.ItemName,
		invoice.Quantity,
		invoice.UnitPrice,
		invoice.TotalAmount,
		invoice.Currency,
		invoice.PDFData,
		createdAt.UTC().Format(time.RFC3339Nano),
	)
	return err
}
