package urn

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// The gate's own check for `<urn>@<instance>` (#41). Library-local: cost, error
// detail and the parser path are not part of the cross-language corpus.

func gateCause(t *testing.T, input, expectedType string) *ParseError {
	t.Helper()
	err := AssertFullyQualifiedUrn(input, expectedType)
	var nq *NotQualifiedError
	if err != nil && !errors.As(err, &nq) {
		t.Fatalf("unexpected error type: %v", err)
	}
	if nq == nil {
		return nil
	}
	return nq.ParseCause
}

// The grammar allows one suffix: every count above one is refused with no
// federation cause.
func TestStackedSuffixesAreRefusedWithoutCause(t *testing.T) {
	for n := 1; n <= 5; n++ {
		input := "hrn:memory:acme.com:slug" + strings.Repeat("@a.example", n)
		var nq *NotQualifiedError
		if err := AssertFullyQualifiedUrn(input, "memory"); !errors.As(err, &nq) {
			t.Errorf("%d suffixes: err = %v", n, err)
		} else if (nq.ParseCause != nil) != (n == 1) {
			t.Errorf("%d suffixes: cause = %v", n, nq.ParseCause)
		}
	}
}

// The bound is loose; the point is a typed refusal in one pass, at the gate and
// in both parsers.
func TestLongSuffixChainIsBounded(t *testing.T) {
	suffixes := strings.Repeat("@a.example", 100_000)
	core := "hrn:memory:acme.com:slug"
	start := time.Now()
	for input, typ := range map[string]string{core + suffixes: "memory", "hrn:node:acme.com:mem:loc" + suffixes: "node"} {
		var nq *NotQualifiedError
		if err := AssertFullyQualifiedUrn(input, typ); !errors.As(err, &nq) {
			t.Errorf("gate: err type %T", err)
		}
	}
	for _, input := range []string{core + suffixes, "hrn:mem:acme.com:slug" + suffixes, "hrn:org:acme.com" + suffixes, core + "#data" + suffixes} {
		var pe *ParseError
		if _, err := ParseUrn(input); !errors.As(err, &pe) {
			t.Errorf("ParseUrn: err type %T", err)
		}
		if _, err := ParseUrnV2(input); !errors.As(err, &pe) {
			t.Errorf("ParseUrnV2: err type %T", err)
		}
	}
	if d := time.Since(start); d > 3*time.Second {
		t.Errorf("took %v", d)
	}
}

func TestSuffixCauseReportsWholeInput(t *testing.T) {
	input := "@holger:notes:loc@other.example"
	_, err := SplitNodeUrn(input)
	var pe *ParseError
	if !errors.As(err, &pe) || pe.Input != input || pe.OffendingSegment != "@other.example" {
		t.Errorf("cause = %+v", pe)
	}
}

// The `::` guard: a v1 memory keeps the type word `memory` on the parser path.
// The corpus row cannot show it, because the gate's own check refuses the input too.
func TestParserPathKeepsMemoryTypeWordForV1(t *testing.T) {
	cause, err := parserFederationCause("acme.com::specs@other.example", "memory")
	if err != nil || cause == nil || cause.Reason != ReasonFederationNotSupported {
		t.Errorf("cause = %+v, err = %v", cause, err)
	}
}
