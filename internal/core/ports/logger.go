package ports

// Logger is a minimal structured logging contract for app/core.
type Logger interface {
	Info(msg string, fields map[string]any)
	Debug(msg string, fields map[string]any)
	Error(msg string, err error, fields map[string]any)
}
