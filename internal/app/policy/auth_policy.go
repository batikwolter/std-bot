package policy

import "github.com/yourorg/bot-platform-template/internal/transport/event"

// Authorizer holds inbound authorization rules.
type Authorizer struct{}

func NewAuthorizer() *Authorizer {
	return &Authorizer{}
}

func (a *Authorizer) AllowEvent(evt event.InboundEvent) bool {
	// TODO: implement tenant/account auth policy.
	return evt.AccountID != ""
}
