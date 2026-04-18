package api

import (
	"encoding/json"
	stdhttp "net/http"

	"github.com/yourorg/bot-platform-template/internal/core/ports"
)

type InternalHandler struct {
	logger ports.Logger
}

func NewInternalHandler(logger ports.Logger) *InternalHandler {
	return &InternalHandler{logger: logger}
}

func (h *InternalHandler) SendMessage(w stdhttp.ResponseWriter, _ *stdhttp.Request) {
	// TODO: wire internal API command for explicit outbound send.
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(stdhttp.StatusNotImplemented)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": "not implemented"})
}
