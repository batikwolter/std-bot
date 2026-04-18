package shared

import "errors"

var (
	ErrUnauthorized       = errors.New("unauthorized")
	ErrRateLimited        = errors.New("rate limited")
	ErrUnsupportedEvent   = errors.New("unsupported event")
	ErrUnsupportedCommand = errors.New("unsupported command")
)
