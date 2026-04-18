package execute_command

import (
	"context"
	"strings"

	"github.com/yourorg/bot-platform-template/internal/app/usecase/generate_invoice_document"
	"github.com/yourorg/bot-platform-template/internal/app/usecase/reply_message"
	"github.com/yourorg/bot-platform-template/internal/core/ports"
	"github.com/yourorg/bot-platform-template/internal/transport/event"
	"github.com/yourorg/bot-platform-template/internal/transport/message"
)

type replier interface {
	Execute(ctx context.Context, req reply_message.Request) (reply_message.Response, error)
}

type invoiceGenerator interface {
	Execute(ctx context.Context, req generate_invoice_document.Request) (generate_invoice_document.Response, error)
}

type Handler struct {
	replier          replier
	invoiceGenerator invoiceGenerator
	logger           ports.Logger
}

type Request struct {
	Command string
	Args    []string
	Event   event.InboundEvent
}

type Response struct {
	Handled bool
}

func NewHandler(replier replier, invoiceGenerator invoiceGenerator, logger ports.Logger) *Handler {
	return &Handler{replier: replier, invoiceGenerator: invoiceGenerator, logger: logger}
}

func (h *Handler) Execute(ctx context.Context, req Request) (Response, error) {
	switch strings.ToLower(req.Command) {
	case "ping":
		return h.handlePing(ctx, req)
	case "inv":
		return h.handleInvoice(ctx, req)
	default:
		return Response{Handled: false}, nil
	}
}

func (h *Handler) handlePing(ctx context.Context, req Request) (Response, error) {
	if req.Event.Message == nil {
		return Response{Handled: true}, nil
	}
	_, err := h.replier.Execute(ctx, reply_message.Request{
		AccountID:      req.Event.AccountID,
		ConversationID: req.Event.Conversation.ID,
		ReplyToID:      req.Event.Message.ID,
		Text:           "pong",
		Metadata:       map[string]any{"source": "execute_command.ping"},
	})
	if err != nil {
		h.logger.Error("execute_command ping failed", err, map[string]any{"event_id": req.Event.EventID})
		return Response{}, err
	}
	return Response{Handled: true}, nil
}

func (h *Handler) handleInvoice(ctx context.Context, req Request) (Response, error) {
	if req.Event.Message == nil {
		return Response{Handled: true}, nil
	}

	invoiceResp, err := h.invoiceGenerator.Execute(ctx, generate_invoice_document.Request{
		EventID:         req.Event.EventID,
		AccountID:       req.Event.AccountID,
		ConversationID:  req.Event.Conversation.ID,
		SourceText:      req.Event.Message.Text,
		DefaultCurrency: "USD",
	})
	if err != nil {
		_, _ = h.replier.Execute(ctx, reply_message.Request{
			AccountID:      req.Event.AccountID,
			ConversationID: req.Event.Conversation.ID,
			ReplyToID:      req.Event.Message.ID,
			Text:           "Invoice command invalid. Use: inv customer=<name> item=<name> qty=<int> price=<number> [currency=<code>]",
			Metadata:       map[string]any{"source": "execute_command.inv.error"},
		})
		return Response{Handled: true}, nil
	}

	_, err = h.replier.Execute(ctx, reply_message.Request{
		AccountID:      req.Event.AccountID,
		ConversationID: req.Event.Conversation.ID,
		ReplyToID:      req.Event.Message.ID,
		Text:           "",
		Document: &message.Document{
			Filename: invoiceResp.Filename,
			MimeType: "application/pdf",
			Data:     invoiceResp.PDFData,
			Caption:  invoiceResp.Caption,
		},
		Metadata: map[string]any{"source": "execute_command.inv"},
	})
	if err != nil {
		h.logger.Error("execute_command inv send failed", err, map[string]any{"event_id": req.Event.EventID})
		return Response{}, err
	}
	return Response{Handled: true}, nil
}
