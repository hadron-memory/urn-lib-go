package urn

import (
	"errors"
	"strings"
	"testing"
)

// Not a corpus case: message wording is not a cross-language contract
// (cor:urn:010:02). The Go twin of urn-lib-js#53: a federation refusal at the
// boundary gate keeps the gate's framing and carries the parse error's message.
func TestFederationRefusalMessageKeepsGateFraming(t *testing.T) {
	input := "hrn:node:acme.com:mem:loc@other.example"
	var qe *NotQualifiedError
	if !errors.As(AssertFullyQualifiedUrn(input, "node"), &qe) || qe.ParseCause == nil {
		t.Fatalf("expected a federation refusal")
	}
	want := `URN "` + input + `" is not fully qualified: ` + qe.ParseCause.Error()
	if qe.Error() != want {
		t.Errorf("got %q, want %q", qe.Error(), want)
	}
	// Every other refusal keeps the ". " prefix.
	err := AssertFullyQualifiedUrn("hrn:node:acme.com", "node")
	if err == nil || !strings.HasPrefix(err.Error(), `URN "hrn:node:acme.com" is not fully qualified. `) {
		t.Errorf("got %v", err)
	}
}
