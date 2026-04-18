package postgres

import (
	"context"
	"database/sql"

	"github.com/yourorg/bot-platform-template/internal/core/domain"
)

// InvoiceRepository persists generated invoices in Postgres.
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
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`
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
		invoice.CreatedAt,
	)
	return err
}
