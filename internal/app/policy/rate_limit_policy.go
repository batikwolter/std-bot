package policy

import "github.com/yourorg/bot-platform-template/internal/transport/event"

// RateLimiter holds per-actor and per-tenant throttling rules.
type RateLimiter struct{}

func NewRateLimiter() *RateLimiter {
	return &RateLimiter{}
}

func (r *RateLimiter) AllowEvent(_ event.InboundEvent) bool {
	// TODO: implement distributed rate limiting.
	return true
}
