package urn

import "fmt"

// Reason is a machine-stable failure code. These ARE part of the fixture
// contract (shared with urn-lib-js); the human message text is not.
type Reason string

const (
	ReasonUnknownType         Reason = "unknown-type"
	ReasonMalformedGrammar    Reason = "malformed-grammar"
	ReasonEmptySegment        Reason = "empty-segment"
	ReasonTrailingDoubleColon Reason = "trailing-double-colon"
	ReasonReservedWordSlug    Reason = "reserved-word-slug"
	ReasonInvalidCharset      Reason = "invalid-charset"
	ReasonSlugNotLowercase    Reason = "slug-not-lowercase"
	ReasonSlugTooLong         Reason = "slug-too-long"
	ReasonLocSegmentRejected  Reason = "loc-segment-rejected"
	ReasonInvalidSegmentShape Reason = "invalid-segment-shape"
	// ReasonFragmentUnsupported — the URN is valid apart from its #<fragment>
	// (urn-lib-js#11). Only "#data" is registered, and only a node/apprun URN may
	// parent it; a v1-grammar URN carries no fragment at all.
	ReasonFragmentUnsupported  Reason = "fragment-unsupported"
	ReasonEmptyBareValue       Reason = "empty-bare-value"
	ReasonAlreadyPrefixedValue Reason = "already-prefixed-bare-value"
	ReasonOrgUrnNotBare        Reason = "org-urn-not-bare"
	ReasonRootIDShaped         Reason = "root-id-shaped"
	ReasonHandleHasDot         Reason = "handle-has-dot"
	ReasonEmptyDerivedSlug     Reason = "empty-derived-slug"
	// ReasonWrongType — a typed parser was given a well-formed URN of another
	// type (urn-lib-go#27).
	ReasonWrongType Reason = "wrong-type"
	// ReasonFederationNotSupported — a complete URN followed by `@<instance>`:
	// federation is reserved, not built (urn-lib-go#16, urn-lib-js#27). The
	// OffendingSegment is the `@<instance>` suffix.
	ReasonFederationNotSupported Reason = "federation-not-supported"
)

// ParseError is returned by every validation/parse entry point on any
// acceptance violation.
type ParseError struct {
	Input            string
	Reason           Reason
	OffendingSegment string
}

func (e *ParseError) Error() string {
	at := ""
	if e.OffendingSegment != "" && e.OffendingSegment != e.Input {
		at = fmt.Sprintf(" at %q", e.OffendingSegment)
	}
	return fmt.Sprintf("URN parse error [%s]%s: %q", e.Reason, at, e.Input)
}
