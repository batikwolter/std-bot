package gowa

import (
	"github.com/yourorg/bot-platform-template/internal/adapters/secondary/messaging/whatsapp/gowa/dto"
	"github.com/yourorg/bot-platform-template/internal/transport/message"
)

// MapOutboundMessage keeps canonical model separate from provider wire contract.
func MapOutboundMessage(msg message.OutboundMessage) dto.SendMessageRequest {
	deviceID := msg.ProviderAccount
	if deviceID == "" {
		deviceID = msg.AccountID
	}
	return dto.SendMessageRequest{
		Phone:    msg.ConversationID,
		To:       msg.ConversationID,
		Text:     msg.Text,
		DeviceID: deviceID,
	}
}

func MapOutboundDocument(msg message.OutboundMessage) dto.SendFileRequest {
	deviceID := msg.ProviderAccount
	if deviceID == "" {
		deviceID = msg.AccountID
	}
	req := dto.SendFileRequest{
		Phone:    msg.ConversationID,
		DeviceID: deviceID,
	}
	if msg.Document != nil {
		req.Caption = msg.Document.Caption
		req.Filename = msg.Document.Filename
		req.FileData = msg.Document.Data
	}
	if req.Caption == "" {
		req.Caption = msg.Text
	}
	if req.Filename == "" {
		req.Filename = "document.pdf"
	}
	return req
}
