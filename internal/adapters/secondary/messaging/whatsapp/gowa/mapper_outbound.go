package gowa

import (
	"github.com/yourorg/bot-platform-template/internal/adapters/secondary/messaging/whatsapp/gowa/dto"
	"github.com/yourorg/bot-platform-template/internal/transport/message"
)

// MapOutboundMessage keeps canonical model separate from provider wire contract.
func MapOutboundMessage(msg message.OutboundMessage) dto.SendMessageRequest {
	return dto.SendMessageRequest{
		AccountID:      msg.AccountID,
		ConversationID: msg.ConversationID,
		ReplyToID:      msg.ReplyToMessage,
		Text:           msg.Text,
		Metadata:       msg.Metadata,
	}
}
