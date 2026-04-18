package middleware

import (
	"fmt"
	stdhttp "net/http"

	"github.com/yourorg/bot-platform-template/internal/core/ports"
)

func Recovery(logger ports.Logger) func(stdhttp.Handler) stdhttp.Handler {
	return func(next stdhttp.Handler) stdhttp.Handler {
		return stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
			defer func() {
				if v := recover(); v != nil {
					logger.Error("panic recovered", fmt.Errorf("%v", v), map[string]any{"path": r.URL.Path})
					w.WriteHeader(stdhttp.StatusInternalServerError)
					_, _ = w.Write([]byte("internal server error"))
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}
