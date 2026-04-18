package ports

import (
	"context"

	"github.com/yourorg/bot-platform-template/internal/core/domain"
)

// InvoiceRepository persists generated invoice documents.
type InvoiceRepository interface {
	Save(ctx context.Context, invoice domain.InvoiceRecord) error
}
