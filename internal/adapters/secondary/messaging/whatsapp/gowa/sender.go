package gowa

import (
	"context"

	"github.com/yourorg/bot-platform-template/internal/adapters/secondary/messaging/whatsapp/gowa/dto"
	"github.com/yourorg/bot-platform-template/internal/core/ports"
	"github.com/yourorg/bot-platform-template/internal/transport/message"
)

// Sender implements Messenger port for WhatsApp via GOWA.
type Sender struct {
	client *Client
	logger ports.Logger
}

func NewSender(client *Client, logger ports.Logger) *Sender {
	return &Sender{client: client, logger: logger}
}

func (s *Sender) Send(ctx context.Context, msg message.OutboundMessage) error {
	// Placeholder for provider account mapping/multi-device routing.
	req := MapOutboundMessage(msg)
	var resp dto.SendMessageResponse
	if err := s.client.PostJSON(ctx, "/api/send", req, &resp); err != nil {
		return err
	}
	s.logger.Info("gowa send success", map[string]any{"message_id": resp.MessageID, "status": resp.Status})
	return nil
}

func (s *Sender) Reply(ctx context.Context, inReplyTo string, msg message.OutboundMessage) error {
	msg.ReplyToMessage = inReplyTo
	return s.Send(ctx, msg)
}

func (s *Sender) Capabilities(_ context.Context, _ string) (message.Capabilities, error) {
	return AdapterCapabilities(), nil
}
