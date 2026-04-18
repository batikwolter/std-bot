package ports

import (
	"context"

	"github.com/yourorg/bot-platform-template/internal/core/domain"
)

// MessageLogRepository persists message audit trail.
type MessageLogRepository interface {
	SaveInbound(ctx context.Context, record domain.MessageRecord) error
	SaveOutbound(ctx context.Context, record domain.MessageRecord) error
	UpdateDeliveryStatus(ctx context.Context, messageID string, status string) error
}
