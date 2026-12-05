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
	if qe.ParseCause.Reason != ReasonFederationNotSupported || qe.ParseCause.OffendingSegment != "@other.example" {
		t.Fatalf("got cause reason %q at %q", qe.ParseCause.Reason, qe.ParseCause.OffendingSegment)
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

// A bare v1 memory (`<org>::<memory>`) is judged as `memory`, not as the flat
// v2 `mem`, so its federated form is still refused at the gate.
func TestFederatedBareV1MemoryIsRefused(t *testing.T) {
	var qe *NotQualifiedError
	err := AssertFullyQualifiedUrn("acme.com::specs@other.example", "memory")
	if !errors.As(err, &qe) || qe.ParseCause == nil || qe.ParseCause.Reason != ReasonFederationNotSupported {
		t.Fatalf("got %v", err)
	}
}

// The typed secret parser refuses a fragment on an otherwise valid secret.
func TestParseSecretUrnV2RefusesFragment(t *testing.T) {
	_, err := ParseSecretUrnV2("hrn:secret:acme.com:key#data")
	var pe *ParseError
	if !errors.As(err, &pe) || pe.Reason != ReasonInvalidSegmentShape || pe.OffendingSegment != "#data" {
		t.Fatalf("got %v", err)
	}
}
