package urn

import (
	"errors"
	"strings"
	"testing"
)

// urn-lib-go#14 (paired with urn-lib-js#25): the fix hint of NotQualifiedError names the v2 URN form and says the
// v1 double-colon form is still accepted on input. The strings are the contract with urn-lib-js (its
// test/qualifyHint.test.ts carries the same ones): change both together.

const v1Note = " The v1 double-colon form is still accepted on input."

var hintCases = []struct{ kind, input, message string }{
	{"org", "", `URN "" is not fully qualified. Expected a org URN with at least 1 hierarchy segment (e.g., "acme.com").`},
	{"memory", "mmdata", `URN "mmdata" is not fully qualified. Expected a memory URN with at least 2 hierarchy segments (org:memory, e.g., "hrn:mem:acme.com:mmdata").` + v1Note},
	{"agent", "coding-agent", `URN "coding-agent" is not fully qualified. Expected a agent URN with at least 2 hierarchy segments (org:agent-slug, e.g., "hrn:agent:acme.com:coding-agent").` + v1Note},
	{"app", "dev-app", `URN "dev-app" is not fully qualified. Expected a app URN with at least 2 hierarchy segments (org:app-slug, e.g., "hrn:app:acme.com:dev-app").` + v1Note},
	{"node", "review:sort-imports", `URN "review:sort-imports" is not fully qualified. Expected a node URN with at least 3 hierarchy segments (org:memory:loc, e.g., "hrn:node:acme.com:mmdata:review:sort-imports").` + v1Note},
	{"edge", "intro:next", `URN "intro:next" is not fully qualified. Expected a edge URN with at least 3 hierarchy segments (org:memory:loc, e.g., "hrn:edge:acme.com:mmdata:intro:next").` + v1Note},
	{"user", "", `URN "" is not fully qualified. Expected a user URN with at least 1 hierarchy segment (the handle, e.g., "holger").`},
	{"secret", "stripe-key", `URN "stripe-key" is not fully qualified. Expected a secret URN with at least 2 hierarchy segments (owner root:name, e.g., "hrn:secret:acme.com:stripe-key"); an App secret is spelled hrn:secret:<root>:app:<app-slug>:<name>.` + v1Note},
}

const hintFallback = `URN "x" is not fully qualified. Use the canonical form "hrn:<type>:<org>:<memory>[:<loc>]" — org and memory slugs are mandatory at the API boundary.` + v1Note

func TestNotQualifiedHintTextPerKind(t *testing.T) {
	for _, c := range hintCases {
		t.Run(c.kind, func(t *testing.T) {
			err := AssertFullyQualifiedUrn(c.input, c.kind)
			var nq *NotQualifiedError
			if !errors.As(err, &nq) {
				t.Fatalf("expected the gate to refuse %q as %s, got %v", c.input, c.kind, err)
			}
			if nq.Code() != "URN_NOT_QUALIFIED" || nq.OffendingValue != c.input || nq.ExpectedType != c.kind {
				t.Fatalf("error shape changed: %+v", nq)
			}
			if got := nq.Error(); got != c.message {
				t.Fatalf("message\n got: %s\nwant: %s", got, c.message)
			}
			if strings.Contains(nq.Error(), "::") {
				t.Fatalf("message still carries a double-colon hint: %s", nq.Error())
			}
		})
	}
}

func TestNotQualifiedHintFallback(t *testing.T) {
	e := &NotQualifiedError{OffendingValue: "x"}
	if e.Error() != hintFallback {
		t.Fatalf("fallback\n got: %s\nwant: %s", e.Error(), hintFallback)
	}
	if strings.Contains(e.Error(), "::") {
		t.Fatal("fallback still carries a double-colon hint")
	}
}

func TestNotQualifiedHintSaysV1StillAccepted(t *testing.T) {
	for _, c := range hintCases {
		if c.kind == "org" || c.kind == "user" {
			continue
		}
		if got := AssertFullyQualifiedUrn(c.input, c.kind).Error(); !strings.Contains(got, "The v1 double-colon form is still accepted on input.") {
			t.Fatalf("%s: no v1 note in %q", c.kind, got)
		}
	}
	// Control: the gate does accept v1, so the note is true.
	if err := AssertFullyQualifiedUrn("acme.com::mmdata::review:sort-imports", "node"); err != nil {
		t.Fatalf("v1 node refused: %v", err)
	}
	if err := AssertFullyQualifiedUrn("acme.com::mmdata", "memory"); err != nil {
		t.Fatalf("v1 memory refused: %v", err)
	}
}

func TestNotQualifiedHintNodeEdgeCarryTypedPrefix(t *testing.T) {
	for _, c := range hintCases {
		if c.kind == "node" && !strings.Contains(AssertFullyQualifiedUrn(c.input, c.kind).Error(), `"hrn:node:acme.com:mmdata:`) {
			t.Fatal("node example lost its prefix")
		}
		if c.kind == "edge" && !strings.Contains(AssertFullyQualifiedUrn(c.input, c.kind).Error(), `"hrn:edge:acme.com:mmdata:`) {
			t.Fatal("edge example lost its prefix")
		}
	}
}
