package generate_invoice_document

import (
	"context"
	"testing"

	"github.com/yourorg/bot-platform-template/internal/core/domain"
)

type fakeInvoiceRepo struct {
	last domain.InvoiceRecord
}

func (f *fakeInvoiceRepo) Save(_ context.Context, inv domain.InvoiceRecord) error {
	f.last = inv
	return nil
}

type testLogger struct{}

func (testLogger) Info(string, map[string]any)         {}
func (testLogger) Debug(string, map[string]any)        {}
func (testLogger) Error(string, error, map[string]any) {}

func TestGenerateInvoiceDocument(t *testing.T) {
	repo := &fakeInvoiceRepo{}
	h := NewHandler(repo, testLogger{})

	resp, err := h.Execute(context.Background(), Request{
		EventID:         "evt-123",
		AccountID:       "acc-1",
		ConversationID:  "628123@s.whatsapp.net",
		SourceText:      "inv customer=Acme item=Service qty=2 price=150",
		DefaultCurrency: "USD",
	})
	if err != nil {
		t.Fatalf("Execute error: %v", err)
	}
	if len(resp.PDFData) == 0 {
		t.Fatalf("expected generated pdf bytes")
	}
	if repo.last.ID == "" {
		t.Fatalf("expected invoice persisted")
	}
}
