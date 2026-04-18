package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	stdhttp "net/http"
)

type requestIDKey struct{}

func RequestID() func(stdhttp.Handler) stdhttp.Handler {
	return func(next stdhttp.Handler) stdhttp.Handler {
		return stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
			rid := r.Header.Get("X-Request-ID")
			if rid == "" {
				rid = randomID()
			}
			w.Header().Set("X-Request-ID", rid)
			ctx := context.WithValue(r.Context(), requestIDKey{}, rid)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetRequestID(ctx context.Context) string {
	if v, ok := ctx.Value(requestIDKey{}).(string); ok {
		return v
	}
	return ""
}

func randomID() string {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return "rid-fallback"
	}
	return hex.EncodeToString(buf)
}
