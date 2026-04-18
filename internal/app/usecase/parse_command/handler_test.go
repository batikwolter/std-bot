package parse_command

import "testing"

func TestInvPrefix(t *testing.T) {
	h := NewHandler()
	resp, err := h.Execute(Request{Text: "inv customer=Acme item=Service qty=1 price=10"})
	if err != nil {
		t.Fatalf("Execute error: %v", err)
	}
	if !resp.IsCommand || resp.Command != "inv" {
		t.Fatalf("expected inv command, got %#v", resp)
	}
	if len(resp.Args) == 0 {
		t.Fatalf("expected args parsed")
	}
}
