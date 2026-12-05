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

// The rule applied to the text before the LAST `@`: the answer alternates.
func TestStackedSuffixesAnswerByLastSplit(t *testing.T) {
	for n := 1; n <= 5; n++ {
		got := gateCause(t, "hrn:memory:acme.com:slug"+strings.Repeat("@a.example", n), "memory") != nil
		if got != (n%2 == 1) {
			t.Errorf("%d suffixes: refused = %v", n, got)
		}
	}
}

func TestLongSuffixChainIsBounded(t *testing.T) {
	start := time.Now()
	for _, n := range []int{1500, 1501} {
		gateCause(t, "hrn:memory:acme.com:slug"+strings.Repeat("@a.example", n), "memory")
	}
	if d := time.Since(start); d > time.Second {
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
