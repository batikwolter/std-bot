package gowa

import "github.com/yourorg/bot-platform-template/internal/transport/message"

func AdapterCapabilities() message.Capabilities {
	return message.Capabilities{
		SupportsReply:        true,
		SupportsMentions:     true,
		SupportsReactions:    false,
		SupportsEditDelete:   false,
		SupportsButtons:      true,
		SupportsMediaUpload:  true,
		SupportsMultiAccount: true,
	}
}
