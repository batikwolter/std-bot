package gowa

import (
	"context"

	"github.com/yourorg/bot-platform-template/internal/adapters/secondary/messaging/whatsapp/gowa/dto"
	"github.com/yourorg/bot-platform-template/internal/core/ports"
	"github.com/yourorg/bot-platform-template/internal/transport/message"
)

// Sender implements Messenger port for WhatsApp via GOWA.
type Sender struct {
	client          *Client
	logger          ports.Logger
	messageEndpoint string
	fileEndpoint    string
}

type SenderConfig struct {
	MessageEndpoint string
	FileEndpoint    string
}

func NewSender(client *Client, logger ports.Logger, cfg SenderConfig) *Sender {
	if cfg.MessageEndpoint == "" {
		cfg.MessageEndpoint = "/send/message"
	}
	if cfg.FileEndpoint == "" {
		cfg.FileEndpoint = "/send/file"
	}
	return &Sender{client: client, logger: logger, messageEndpoint: cfg.MessageEndpoint, fileEndpoint: cfg.FileEndpoint}
}

func (s *Sender) Send(ctx context.Context, msg message.OutboundMessage) error {
	if msg.Document != nil {
		return s.sendDocument(ctx, msg)
	}
	// Placeholder for provider account mapping/multi-device routing.
	req := MapOutboundMessage(msg)
	var resp dto.SendMessageResponse
	if err := s.client.PostJSON(ctx, s.messageEndpoint, req, &resp); err != nil {
		return err
	}
	messageID := resp.Results.MessageID
	if messageID == "" {
		messageID = resp.MessageID
	}
	status := resp.Results.Status
	if status == "" {
		status = resp.Status
	}
	s.logger.Info("gowa send success", map[string]any{"message_id": messageID, "status": status})
	return nil
}

func (s *Sender) Reply(ctx context.Context, inReplyTo string, msg message.OutboundMessage) error {
	msg.ReplyToMessage = inReplyTo
	return s.Send(ctx, msg)
}

func (s *Sender) Capabilities(_ context.Context, _ string) (message.Capabilities, error) {
	return AdapterCapabilities(), nil
}

func (s *Sender) sendDocument(ctx context.Context, msg message.OutboundMessage) error {
	req := MapOutboundDocument(msg)
	fields := map[string]string{
		"phone": req.Phone,
	}
	if req.Caption != "" {
		fields["caption"] = req.Caption
	}
	headers := map[string]string{}
	if req.DeviceID != "" {
		headers["X-Device-Id"] = req.DeviceID
	}
	var resp dto.SendMessageResponse
	if err := s.client.PostMultipartFile(ctx, s.fileEndpoint, "file", req.Filename, req.FileData, fields, headers, &resp); err != nil {
		return err
	}
	messageID := resp.Results.MessageID
	if messageID == "" {
		messageID = resp.MessageID
	}
	status := resp.Results.Status
	if status == "" {
		status = resp.Status
	}
	s.logger.Info("gowa send document success", map[string]any{"message_id": messageID, "status": status})
	return nil
}
