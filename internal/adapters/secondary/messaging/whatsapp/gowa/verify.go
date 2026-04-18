package gowa

import (
	"net/http"
)

// VerifyInboundSignature is placeholder for webhook signature/auth validation.
func VerifyInboundSignature(headers http.Header, _ []byte) error {
	// TODO: enforce real signature verification.
	_ = headers.Get("X-Signature")
	return nil
}
