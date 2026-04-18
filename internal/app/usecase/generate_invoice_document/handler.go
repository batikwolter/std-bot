package generate_invoice_document

import (
	"bytes"
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jung-kurt/gofpdf"
	"github.com/yourorg/bot-platform-template/internal/core/domain"
	"github.com/yourorg/bot-platform-template/internal/core/ports"
)

type Handler struct {
	repo   ports.InvoiceRepository
	logger ports.Logger
}

type Request struct {
	EventID         string
	AccountID       string
	ConversationID  string
	SourceText      string
	DefaultCurrency string
}

type Response struct {
	InvoiceID   string
	Filename    string
	Caption     string
	PDFData     []byte
	Customer    string
	Item        string
	Quantity    int
	UnitPrice   float64
	TotalAmount float64
	Currency    string
}

func NewHandler(repo ports.InvoiceRepository, logger ports.Logger) *Handler {
	return &Handler{repo: repo, logger: logger}
}

func (h *Handler) Execute(ctx context.Context, req Request) (Response, error) {
	parsed, err := parseInvoiceInput(req.SourceText, req.DefaultCurrency)
	if err != nil {
		return Response{}, err
	}

	invoiceID := req.EventID
	if strings.TrimSpace(invoiceID) == "" {
		invoiceID = fmt.Sprintf("inv-%d", time.Now().UTC().UnixNano())
	}
	filename := fmt.Sprintf("invoice-%s.pdf", strings.ReplaceAll(invoiceID, "/", "-"))
	createdAt := time.Now().UTC()

	pdfData, err := buildInvoicePDF(invoicePDFData{
		InvoiceID: invoiceID,
		CreatedAt: createdAt,
		Customer:  parsed.Customer,
		Item:      parsed.Item,
		Quantity:  parsed.Quantity,
		UnitPrice: parsed.UnitPrice,
		Currency:  parsed.Currency,
	})
	if err != nil {
		return Response{}, err
	}

	record := domain.InvoiceRecord{
		ID:             invoiceID,
		AccountID:      req.AccountID,
		ConversationID: req.ConversationID,
		CustomerName:   parsed.Customer,
		ItemName:       parsed.Item,
		Quantity:       parsed.Quantity,
		UnitPrice:      parsed.UnitPrice,
		TotalAmount:    parsed.TotalAmount,
		Currency:       parsed.Currency,
		PDFData:        pdfData,
		CreatedAt:      createdAt,
	}
	if err := h.repo.Save(ctx, record); err != nil {
		return Response{}, err
	}

	h.logger.Info("invoice generated", map[string]any{"invoice_id": invoiceID, "conversation_id": req.ConversationID})

	return Response{
		InvoiceID:   invoiceID,
		Filename:    filename,
		Caption:     fmt.Sprintf("Invoice %s total %s %.2f", invoiceID, parsed.Currency, parsed.TotalAmount),
		PDFData:     pdfData,
		Customer:    parsed.Customer,
		Item:        parsed.Item,
		Quantity:    parsed.Quantity,
		UnitPrice:   parsed.UnitPrice,
		TotalAmount: parsed.TotalAmount,
		Currency:    parsed.Currency,
	}, nil
}

type parsedInvoice struct {
	Customer    string
	Item        string
	Quantity    int
	UnitPrice   float64
	TotalAmount float64
	Currency    string
}

func parseInvoiceInput(raw, defaultCurrency string) (parsedInvoice, error) {
	trimmed := strings.TrimSpace(raw)
	if strings.HasPrefix(strings.ToLower(trimmed), "inv") {
		trimmed = strings.TrimSpace(trimmed[3:])
	}
	fields := strings.Fields(trimmed)
	kv := map[string]string{}
	for _, field := range fields {
		parts := strings.SplitN(field, "=", 2)
		if len(parts) != 2 {
			continue
		}
		kv[strings.ToLower(strings.TrimSpace(parts[0]))] = strings.TrimSpace(parts[1])
	}

	customer := kv["customer"]
	item := kv["item"]
	qtyRaw := kv["qty"]
	priceRaw := kv["price"]
	currency := strings.ToUpper(kv["currency"])
	if currency == "" {
		currency = strings.ToUpper(defaultCurrency)
	}
	if currency == "" {
		currency = "USD"
	}
	if customer == "" || item == "" || qtyRaw == "" || priceRaw == "" {
		return parsedInvoice{}, fmt.Errorf("invalid invoice command. expected: inv customer=<name> item=<name> qty=<int> price=<number> [currency=<code>]")
	}
	qty, err := strconv.Atoi(qtyRaw)
	if err != nil || qty <= 0 {
		return parsedInvoice{}, fmt.Errorf("qty must be positive integer")
	}
	price, err := strconv.ParseFloat(priceRaw, 64)
	if err != nil || price <= 0 {
		return parsedInvoice{}, fmt.Errorf("price must be positive number")
	}
	total := float64(qty) * price
	return parsedInvoice{
		Customer:    customer,
		Item:        item,
		Quantity:    qty,
		UnitPrice:   price,
		TotalAmount: total,
		Currency:    currency,
	}, nil
}

type invoicePDFData struct {
	InvoiceID string
	CreatedAt time.Time
	Customer  string
	Item      string
	Quantity  int
	UnitPrice float64
	Currency  string
}

func buildInvoicePDF(data invoicePDFData) ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()
	pdf.SetFont("Arial", "B", 18)
	pdf.Cell(40, 10, "INVOICE")
	pdf.Ln(12)

	pdf.SetFont("Arial", "", 12)
	pdf.Cell(0, 8, fmt.Sprintf("Invoice ID: %s", data.InvoiceID))
	pdf.Ln(7)
	pdf.Cell(0, 8, fmt.Sprintf("Date: %s", data.CreatedAt.Format("2006-01-02 15:04 UTC")))
	pdf.Ln(7)
	pdf.Cell(0, 8, fmt.Sprintf("Customer: %s", data.Customer))
	pdf.Ln(12)

	total := float64(data.Quantity) * data.UnitPrice
	pdf.SetFont("Arial", "B", 12)
	pdf.CellFormat(70, 8, "Item", "1", 0, "", false, 0, "")
	pdf.CellFormat(25, 8, "Qty", "1", 0, "", false, 0, "")
	pdf.CellFormat(45, 8, "Unit Price", "1", 0, "", false, 0, "")
	pdf.CellFormat(45, 8, "Total", "1", 1, "", false, 0, "")

	pdf.SetFont("Arial", "", 12)
	pdf.CellFormat(70, 8, data.Item, "1", 0, "", false, 0, "")
	pdf.CellFormat(25, 8, fmt.Sprintf("%d", data.Quantity), "1", 0, "R", false, 0, "")
	pdf.CellFormat(45, 8, fmt.Sprintf("%s %.2f", data.Currency, data.UnitPrice), "1", 0, "R", false, 0, "")
	pdf.CellFormat(45, 8, fmt.Sprintf("%s %.2f", data.Currency, total), "1", 1, "R", false, 0, "")
	pdf.Ln(8)

	pdf.SetFont("Arial", "B", 13)
	pdf.Cell(0, 8, fmt.Sprintf("Grand Total: %s %.2f", data.Currency, total))

	var out bytes.Buffer
	if err := pdf.Output(&out); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
