package observability

import (
	"log/slog"
	"os"
	"strings"
)

type StdLogger struct {
	inner *slog.Logger
}

func NewLogger(level string) *StdLogger {
	var lvl slog.Level
	switch strings.ToLower(level) {
	case "debug":
		lvl = slog.LevelDebug
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}
	h := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl})
	return &StdLogger{inner: slog.New(h)}
}

func (l *StdLogger) Info(msg string, fields map[string]any) {
	l.inner.Info(msg, toAttrs(fields)...)
}

func (l *StdLogger) Debug(msg string, fields map[string]any) {
	l.inner.Debug(msg, toAttrs(fields)...)
}

func (l *StdLogger) Error(msg string, err error, fields map[string]any) {
	attrs := toAttrs(fields)
	if err != nil {
		attrs = append(attrs, slog.String("error", err.Error()))
	}
	l.inner.Error(msg, attrs...)
}

func toAttrs(fields map[string]any) []any {
	if len(fields) == 0 {
		return nil
	}
	attrs := make([]any, 0, len(fields)*2)
	for k, v := range fields {
		attrs = append(attrs, k, v)
	}
	return attrs
}
