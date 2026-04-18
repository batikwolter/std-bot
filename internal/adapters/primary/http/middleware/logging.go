package middleware

import (
	stdhttp "net/http"
	"time"

	"github.com/yourorg/bot-platform-template/internal/core/ports"
)

func AccessLog(logger ports.Logger) func(stdhttp.Handler) stdhttp.Handler {
	return func(next stdhttp.Handler) stdhttp.Handler {
		return stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
			start := time.Now()
			next.ServeHTTP(w, r)
			logger.Info("http request", map[string]any{
				"method":      r.Method,
				"path":        r.URL.Path,
				"request_id":  GetRequestID(r.Context()),
				"duration_ms": time.Since(start).Milliseconds(),
			})
		})
	}
}
