package domain

import "time"

// InvoiceRecord stores generated invoice metadata and binary content.
type InvoiceRecord struct {
	ID             string
	AccountID      string
	ConversationID string
	CustomerName   string
	ItemName       string
	Quantity       int
	UnitPrice      float64
	TotalAmount    float64
	Currency       string
	PDFData        []byte
	CreatedAt      time.Time
}
