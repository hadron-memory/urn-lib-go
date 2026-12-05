package urn

// Federation reservation (urn-lib-go#16, the Go twin of urn-lib-js#27;
// hadron-server#700, cor:urn:010:02).
//
// `@` is reserved as the cross-server delimiter: `<urn>@<instance>` names an
// entity on an off-federation server. Resolving that form is later work, so for
// now a complete URN followed by `@<instance>` is REFUSED with a typed reason
// (ReasonFederationNotSupported): never parsed, never stripped back to the local
// URN, and never reported as the generic charset error it would otherwise hit.

import (
	"errors"
	"regexp"
	"strings"
)

// One DNS label: 1-63 ASCII letters/digits, inner hyphens allowed. An instance
// is a DOTTED hostname: two or more labels (`other.example`). The spec names no
// instance grammar beyond `<urn>@<instance>`; a server is addressed by its
// domain, and requiring the dot keeps an `@` typed inside a final atom
// (`hrn:secret:acme.com:app:ops:ke@y`) on its existing charset refusal. Anything
// that is not such a hostname keeps the input's original refusal.
const instanceLabel = `[A-Za-z0-9](?:[A-Za-z0-9-]{0,61}[A-Za-z0-9])?`

var instanceRe = regexp.MustCompile(`^` + instanceLabel + `(?:\.` + instanceLabel + `)+$`)

// federationSuffixCause decides whether a REJECTED input is a complete URN
// plus an `@<instance>` suffix, judged by parse (the same entry point that
// rejected it). The URN is the text before the LAST `@`, since a v1 URN may
// itself carry an `@<handle>` owner sigil. It returns the federation refusal as
// cause, or nil when the input is broken for another reason (its original error then
// stands): the suffix is not a hostname, or the text before it is not a URN
// parse accepts. An error from parse that is not a *ParseError is not a refusal:
// it is propagated unchanged as parseErr.
//
// The parsers call this only on an input they have already refused; the boundary
// gate also calls it on one its shape check would accept (#41). The core is strictly shorter than input, so a parse that calls back
// into this check terminates.
func federationSuffixCause(input string, parse func(string) error) (cause *ParseError, parseErr error) {
	at := strings.LastIndexByte(input, '@')
	if at <= 0 {
		return nil, nil
	}
	instance := input[at+1:]
	if !instanceRe.MatchString(instance) {
		return nil, nil
	}
	if err := parse(input[:at]); err != nil {
		var pe *ParseError
		if errors.As(err, &pe) {
			return nil, nil
		}
		return nil, err
	}
	return &ParseError{Input: input, Reason: ReasonFederationNotSupported, OffendingSegment: "@" + instance}, nil
}
