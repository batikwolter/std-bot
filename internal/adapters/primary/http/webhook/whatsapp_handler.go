package webhook

import (
	"encoding/json"
	stdhttp "net/http"

	"github.com/yourorg/bot-platform-template/internal/adapters/secondary/messaging/whatsapp/gowa"
	"github.com/yourorg/bot-platform-template/internal/adapters/secondary/messaging/whatsapp/gowa/dto"
	"github.com/yourorg/bot-platform-template/internal/core/ports"
)

// WhatsAppHandler is HTTP transformer boundary: provider DTO -> canonical event -> queue.
type WhatsAppHandler struct {
	queue  ports.JobQueue
	logger ports.Logger
}

func NewWhatsAppHandler(queue ports.JobQueue, logger ports.Logger) *WhatsAppHandler {
	return &WhatsAppHandler{queue: queue, logger: logger}
}

func (h *WhatsAppHandler) ServeHTTP(w stdhttp.ResponseWriter, r *stdhttp.Request) {
	if err := gowa.VerifyInboundSignature(r.Header, nil); err != nil {
		h.logger.Error("webhook signature verification failed", err, nil)
		w.WriteHeader(stdhttp.StatusUnauthorized)
		return
	}

	var payload dto.WebhookPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		h.logger.Error("webhook decode failed", err, nil)
		w.WriteHeader(stdhttp.StatusBadRequest)
		return
	}

	evt, err := gowa.MapInboundWebhook(payload)
	if err != nil {
		h.logger.Error("webhook map failed", err, nil)
		w.WriteHeader(stdhttp.StatusBadRequest)
		return
	}

	if err := h.queue.EnqueueInboundEvent(r.Context(), evt); err != nil {
		h.logger.Error("webhook enqueue failed", err, map[string]any{"event_id": evt.EventID})
		w.WriteHeader(stdhttp.StatusInternalServerError)
		return
	}

	w.WriteHeader(stdhttp.StatusAccepted)
	_, _ = w.Write([]byte(`{"status":"queued"}`))
}
