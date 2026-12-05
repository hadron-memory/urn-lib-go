package urn

import (
	"regexp"
	"strings"
)

// Grammar v2 — the FLAT, pool-rooted forms (hadron-server#694, decision
// D-2026-07-15-001). ADDITIVE and coexisting with the v1 surface. See
// urn-lib-js src/v2.ts for the full contract.
//
// v2 shape:  hrn:<type>:<root>[:<segment>...][#<fragment>]  (single colon)
//
// Per-entity arity/container semantics (#696, decision D-2026-07-15-006):
//   secret   hrn:secret:<root>:<name>                 — org/user root + 1 name atom;
//            hrn:secret:<root>:app:<app-slug>:<name>  — the App shape (literal `app`).
//   apprun   hrn:apprun:<root>:<app>:<run-id>         — fixed 2 segments.
//   worker   hrn:worker:<root>:<app>:<worker-slug>    — fixed 2 segments. The leaf
//            is the Worker's DERIVED slug column, never its display name (which
//            carries no charset constraint) — see cor:agt:020:02.
//   noderev  hrn:noderev:<root>:<mem>:<loc...>:<rev>  — END-ANCHORED: last atom
//            is the revision id, first post-root atom is the memory, everything
//            between is the (variable-length, opaque) node loc.
//   node/edge  the loc is an OPAQUE terminal (never re-split into source:target).
//   node-data  <node-or-apprun-urn>#data              — #data fragment.

// V2URNTypes — the v2 type registry (SEEDED; finalized in #698). Note the
// renames vs v1 (memory->mem) and additions (apprun, noderev, appkey, ...);
// `data` is demoted to a #fragment and is NOT a type.
var V2URNTypes = []string{
	"org", "user", "mem", "agent", "app", "node", "edge", "asset", "secret",
	"apprun", "worker", "ticker", "agenttask", "eventcode", "appevent", "grant", "noderev", "appkey", "aiconf", "tool", "server", "userapikey",
	"agentschedule", "agentwebhook", "license", "subscription", "usage",
	"reference", "session", "platform",
}

var v2TypeSet = func() map[string]bool {
	m := map[string]bool{}
	for _, t := range V2URNTypes {
		m[t] = true
	}
	return m
}()

// v2Fragments — the fragment words valid on a v2 URN (v2 demotes node-data to a
// #data fragment of its parent node/apprun, #696).
var v2Fragments = map[string]bool{"data": true}

// v2FragmentParentTypes — the types a #data fragment may hang off.
var v2FragmentParentTypes = map[string]bool{"node": true, "apprun": true}

// ParsedURNV2 is the result of ParseUrnV2. JSON tags match the corpus.
type ParsedURNV2 struct {
	Scheme   string   `json:"scheme"`
	Type     string   `json:"type"`
	Root     string   `json:"root"`
	Segments []string `json:"segments"`
	// Fragment is present only when the URN carried a #<fragment> suffix.
	Fragment string `json:"fragment,omitempty"`
}

// ParsedNodeRevURNV2 is the END-ANCHORED decomposition of a hrn:noderev URN.
type ParsedNodeRevURNV2 struct {
	Scheme string `json:"scheme"`
	Type   string `json:"type"`
	Root   string `json:"root"`
	Memory string `json:"memory"`
	Loc    string `json:"loc"`
	Rev    string `json:"rev"`
}

var v2PrefixRe = regexp.MustCompile(`^(hrn|urn):([a-z][a-z0-9-]*):(.+)$`)

// validateV2Arity enforces the #696 per-type flat-segment arity. `segments` is
// everything AFTER the root atom. Only the fixed-shape types constrain arity;
// node/edge/mem/... keep the leaf-unbounded generic form.
func validateV2Arity(input, typ, root string, segments []string) error {
	switch typ {
	case "secret":
		if !validSecretShape(root, segments) {
			return &ParseError{Input: input, Reason: ReasonInvalidSegmentShape}
		}
	case "apprun", "worker", "ticker", "agenttask", "eventcode", "appevent", "grant", "appkey":
		if len(segments) != 2 {
			return &ParseError{Input: input, Reason: ReasonInvalidSegmentShape}
		}
	case "aiconf":
		if !validAiConfShape(root, segments) {
			return &ParseError{Input: input, Reason: ReasonInvalidSegmentShape}
		}
	case "noderev":
		if len(segments) < 3 {
			return &ParseError{Input: input, Reason: ReasonInvalidSegmentShape}
		}
	case "node", "edge": // <root>:<mem>:<loc...> — a memory + at least one loc atom.
		if len(segments) < 2 {
			return &ParseError{Input: input, Reason: ReasonInvalidSegmentShape}
		}
	}
	return nil
}

// v2ReservedRoots are the roots the spec reserves (registration-time refusal is
// a separate follow-up, urn-lib-js#33); an aiconf under one
// is platform-owned and carries only its name (cor:urn:010:01, Holger R2/R3).
// Matched case-insensitively so a differently-cased root cannot slip into the
// ordinary owner-kind arm; owner-kind words stay exact lowercase.
var v2ReservedRoots = map[string]bool{"server": true, "platform": true}

// validAiConfShape reports whether `segments` (everything after the root) is a
// legal aiconf shape. The kind word decides the arity: `org` takes exactly 2
// (org:<name>), `app`/`agent` exactly 3 (<kind>:<owner-slug>:<name>), anything
// else is refused. A HadronServer owner has no URN form, so `server` is refused
// as a kind. Under a reserved root the type takes exactly ONE part, the name.
func validAiConfShape(root string, segments []string) bool {
	if v2ReservedRoots[strings.ToLower(root)] {
		return len(segments) == 1
	}
	if len(segments) == 0 {
		return false
	}
	switch segments[0] {
	case "org":
		return len(segments) == 2
	case "app", "agent":
		return len(segments) == 3
	}
	return false
}

// secretAppMarker is the literal middle word of the App secret shape. Exact
// lowercase, like aiconf's kind words: `APP` names nothing, and `memory`, `org`,
// `agent` or `user` in that position name no shape either (cor:urn:010:01 r81).
const secretAppMarker = "app"

// validSecretShape reports whether `segments` (everything after the root) is a
// legal secret shape. ARITY decides: one part is the flat org/user secret (so a
// secret named `app` stays flat), exactly three parts led by the literal `app`
// marker is the App shape <root>:app:<app-slug>:<name>. Two parts, and anything
// longer that is not the App shape, are refused. The App shape never takes a
// reserved root (server, platform; any case), which owns no App.
func validSecretShape(root string, segments []string) bool {
	switch len(segments) {
	case 1:
		return true
	case 3:
		return segments[0] == secretAppMarker && !v2ReservedRoots[strings.ToLower(root)]
	}
	return false
}

// ParseUrnV2 parses a STRICT grammar-v2 flat URN. Rejects v1 constructs (the ::
// hierarchy separator and the @/user: root sigil). Enforces the #696 per-entity
// arity and the #data fragment rules. A complete v2 URN followed by
// `@<instance>` is refused as ReasonFederationNotSupported (#16).
func ParseUrnV2(input string) (ParsedURNV2, error) {
	p, err := parseUrnV2Strict(input)
	if err != nil {
		// A complete flat-v2 URN followed by `@<instance>` gets the typed
		// federation refusal instead of the charset error its `@` would raise.
		fed, defect := federationSuffixCause(input, func(core string) error {
			_, err := parseUrnV2Strict(core)
			return err
		})
		if defect != nil {
			return ParsedURNV2{}, defect
		}
		if fed != nil {
			return ParsedURNV2{}, fed
		}
		return ParsedURNV2{}, err
	}
	return p, nil
}

// parseUrnV2Strict is the strict v2 grammar itself; ParseUrnV2 adds the
// federation refusal around it.
func parseUrnV2Strict(input string) (ParsedURNV2, error) {
	// Split off an optional trailing #<fragment> first (v2 node-data, #696).
	fragment := ""
	core := input
	if i := strings.IndexByte(input, '#'); i != -1 {
		fragment = input[i+1:]
		core = input[:i]
		if !v2Fragments[fragment] {
			return ParsedURNV2{}, &ParseError{Input: input, Reason: ReasonInvalidSegmentShape, OffendingSegment: "#" + fragment}
		}
	}
	m := v2PrefixRe.FindStringSubmatch(core)
	if m == nil {
		return ParsedURNV2{}, &ParseError{Input: input, Reason: ReasonMalformedGrammar}
	}
	typ, rest := m[2], m[3]
	if !v2TypeSet[typ] {
		return ParsedURNV2{}, &ParseError{Input: input, Reason: ReasonUnknownType}
	}
	if strings.Contains(rest, "::") {
		return ParsedURNV2{}, &ParseError{Input: input, Reason: ReasonMalformedGrammar}
	}
	atoms := strings.Split(rest, ":")
	for _, atom := range atoms {
		if err := ValidateAtomShape(input, atom); err != nil {
			return ParsedURNV2{}, err
		}
	}
	segments := []string{}
	if len(atoms) > 1 {
		segments = atoms[1:]
	}
	if err := validateV2Arity(input, typ, atoms[0], segments); err != nil {
		return ParsedURNV2{}, err
	}
	if fragment != "" && !v2FragmentParentTypes[typ] {
		return ParsedURNV2{}, &ParseError{Input: input, Reason: ReasonInvalidSegmentShape, OffendingSegment: "#" + fragment}
	}
	return ParsedURNV2{Scheme: "hrn", Type: typ, Root: atoms[0], Segments: segments, Fragment: fragment}, nil
}

// ComposeUrnV2 composes a canonical grammar-v2 flat URN.
func ComposeUrnV2(typ, root string, segments ...string) (string, error) {
	if !v2TypeSet[typ] {
		return "", &ParseError{Input: typ, Reason: ReasonUnknownType, OffendingSegment: typ}
	}
	if err := ValidateAtomShape(root, root); err != nil {
		return "", err
	}
	for _, s := range segments {
		if err := ValidateAtomShape(s, s); err != nil {
			return "", err
		}
	}
	all := append([]string{root}, segments...)
	urn := CanonicalScheme + ":" + typ + ":" + strings.Join(all, ":")
	// Validate arity against the FULL composed URN so a thrown error's Input
	// reflects what the caller asked for (not a truncated prefix).
	if err := validateV2Arity(urn, typ, root, segments); err != nil {
		return "", err
	}
	return urn, nil
}

// IsFlatV2 reports whether input is already a canonical grammar-v2 flat URN.
func IsFlatV2(input string) bool {
	p, err := ParseUrnV2(input)
	if err != nil {
		return false
	}
	all := append([]string{p.Root}, p.Segments...)
	out := CanonicalScheme + ":" + p.Type + ":" + strings.Join(all, ":")
	if p.Fragment != "" {
		out += "#" + p.Fragment
	}
	return out == input
}

// ─── Per-entity typed helpers (#696) ────────────────────────────────────────

// ComposeSecretUrnV2 composes hrn:secret:<root>:<name> (org/user root + name).
func ComposeSecretUrnV2(root, name string) (string, error) {
	return ComposeUrnV2("secret", root, name)
}

// ComposeAppSecretUrnV2 composes hrn:secret:<root>:app:<app-slug>:<name>, a
// secret owned by an App (cor:urn:010:01). It emits the lowercase `app` marker
// and refuses everything ParseUrnV2 refuses: a reserved root and a malformed
// slug or name.
func ComposeAppSecretUrnV2(root, appSlug, name string) (string, error) {
	return ComposeUrnV2("secret", root, secretAppMarker, appSlug, name)
}

// SecretOwnerKind says which shape a secret URN has.
type SecretOwnerKind string

const (
	// SecretOwnerApp is the App shape hrn:secret:<root>:app:<app-slug>:<name>.
	SecretOwnerApp SecretOwnerKind = "app"
	// SecretOwnerRoot is the flat shape hrn:secret:<root>:<name>, owned by the
	// org or user the root names (the URN alone cannot tell those two apart).
	SecretOwnerRoot SecretOwnerKind = "root"
)

// ParsedSecretURNV2 is the typed decomposition of a v2 secret URN, so a
// consumer never re-derives the arity rule (cor:api:240:01).
type ParsedSecretURNV2 struct {
	Scheme    string          `json:"scheme"`
	Type      string          `json:"type"`
	Root      string          `json:"root"`
	OwnerKind SecretOwnerKind `json:"ownerKind"`
	// AppSlug is present only for the App shape.
	AppSlug string `json:"appSlug,omitempty"`
	Name    string `json:"name"`
}

// ParseSecretUrnV2 parses a hrn:secret URN (either shape) and reports which
// shape it is. Anything ParseUrnV2 refuses is refused; a well-formed URN of
// another type is refused as ReasonWrongType.
func ParseSecretUrnV2(input string) (ParsedSecretURNV2, error) {
	p, err := ParseUrnV2(input)
	if err != nil {
		return ParsedSecretURNV2{}, err
	}
	// No fragment check: ParseUrnV2 already refuses a fragment on a secret.
	if p.Type != "secret" {
		return ParsedSecretURNV2{}, &ParseError{Input: input, Reason: ReasonWrongType}
	}
	if len(p.Segments) == 3 {
		return ParsedSecretURNV2{Scheme: "hrn", Type: "secret", Root: p.Root, OwnerKind: SecretOwnerApp, AppSlug: p.Segments[1], Name: p.Segments[2]}, nil
	}
	return ParsedSecretURNV2{Scheme: "hrn", Type: "secret", Root: p.Root, OwnerKind: SecretOwnerRoot, Name: p.Segments[0]}, nil
}

// ComposeAppRunUrnV2 composes hrn:apprun:<root>:<app>:<run-id>.
func ComposeAppRunUrnV2(root, app, runID string) (string, error) {
	return ComposeUrnV2("apprun", root, app, runID)
}

// ComposeWorkerUrnV2 composes hrn:worker:<root>:<app>:<worker-slug> — a Worker,
// the named casting of an Agent into an App (cor:dmo:050:11). The leaf atom is
// the Worker's stored `slug` column, DERIVED from its name at cast time and
// iterated to uniqueness; it is never the display name, which carries no charset
// constraint and may collide after slugification (cor:agt:020:02).
func ComposeWorkerUrnV2(root, app, workerSlug string) (string, error) {
	return ComposeUrnV2("worker", root, app, workerSlug)
}

// ComposeTickerUrnV2 composes hrn:ticker:<root>:<app>:<ticker-slug> using the permanent derived slug.
func ComposeTickerUrnV2(root, app, tickerSlug string) (string, error) {
	return ComposeUrnV2("ticker", root, app, tickerSlug)
}

// ComposeGrantUrnV2 composes hrn:grant:<root>:<app>:<grant-id> (cor:urn:010:01).
// The grant id follows the ordinary atom rules; it is not restricted to UUIDs.
func ComposeGrantUrnV2(root, app, grantID string) (string, error) {
	return ComposeUrnV2("grant", root, app, grantID)
}

// ComposeAppKeyUrnV2 composes hrn:appkey:<root>:<app>:<key-id> (cor:urn:010:01
// App key row, Decided Holger 2026-11-26, answer A on hadron-server#4528). The
// leaf is the key's id, never its label, preview or hash; the URN is computed,
// not stored. The id follows the ordinary atom rules only — the server's Prisma
// default is a cuid and its client extension mints its own ids, so more than
// one shape exists and no id format is matched here. Renaming the App
// re-addresses every key (old spellings keep resolving through the rename
// alias, cor:urn:030:01), so persist the key id, not the URN string.
func ComposeAppKeyUrnV2(root, app, keyID string) (string, error) {
	return ComposeUrnV2("appkey", root, app, keyID)
}

// ComposeAgentTaskUrnV2 composes hrn:agenttask:<root>:<app>:<handle> using the
// task's handle, emitted lower case (ruling 0278): the URN is computed at read
// time from org, App and handle, entirely in lower case — AT3.405 composes as
// …:at3.405. The handle is task-scoped and permanent (ruling 0065); input
// matching stays case-insensitive, and ParseUrnV2 keeps leaf atoms verbatim.
// The fold is ASCII-only (A-Z, via lowerASCII): a non-ASCII character is left
// as typed and refused by the atom charset. A Unicode fold would compose URNs
// the charset rule refuses — strings.ToLower folds U+212A (KELVIN SIGN) and
// U+0130 to plain ASCII — and urn-lib-js answers differently for U+0130, so
// the corpus pins both inputs as invalid-charset (corpus v25).
func ComposeAgentTaskUrnV2(root, app, handle string) (string, error) {
	return ComposeUrnV2("agenttask", root, app, lowerASCII(handle))
}

// lowerASCII folds A-Z to a-z and leaves every other byte — including all
// non-ASCII input, whose UTF-8 bytes are all >= 0x80 — exactly as given. Used
// for the agent-task handle leaf, where a Unicode-aware fold would change
// which inputs the atom charset accepts (see ComposeAgentTaskUrnV2).
func lowerASCII(s string) string {
	b := []byte(s)
	for i, c := range b {
		if 'A' <= c && c <= 'Z' {
			b[i] = c + 'a' - 'A'
		}
	}
	return string(b)
}

// ComposeAppEventUrnV2 composes hrn:appevent:<root>:<app-slug>:<event-id>, an App event-stream row (cor:urn:010:01). v2-only.
func ComposeAppEventUrnV2(root, appSlug, eventID string) (string, error) {
	return ComposeUrnV2("appevent", root, appSlug, eventID)
}

// ComposeEventCodeUrnV2 composes hrn:eventcode:<root>:<agent-slug>:<code>, keyed on the Team Agent (cor:urn:010:01).
func ComposeEventCodeUrnV2(root, agentSlug, code string) (string, error) {
	return ComposeUrnV2("eventcode", root, agentSlug, code)
}

// ComposeNodeRevUrnV2 composes hrn:noderev:<root>:<mem>:<loc...>:<rev>. `loc`
// may be a multi-atom node loc (colon-joined); it is split into its atoms so the
// terminal rev stays end-anchored.
func ComposeNodeRevUrnV2(root, mem, loc, rev string) (string, error) {
	locAtoms := strings.Split(loc, ":")
	segments := make([]string, 0, 2+len(locAtoms))
	segments = append(segments, mem)
	segments = append(segments, locAtoms...)
	segments = append(segments, rev)
	return ComposeUrnV2("noderev", root, segments...)
}

// ComposeDataFragmentV2 appends the #data fragment to a v2 node or apprun URN.
func ComposeDataFragmentV2(parentURN string) (string, error) {
	p, err := ParseUrnV2(parentURN)
	if err != nil {
		return "", err
	}
	if !v2FragmentParentTypes[p.Type] || p.Fragment != "" {
		return "", &ParseError{Input: parentURN, Reason: ReasonInvalidSegmentShape, OffendingSegment: parentURN}
	}
	// Recompose from the parsed pieces so the result is always canonical hrn: —
	// a legacy urn:-scheme parent must not leak its scheme into the emission.
	all := append([]string{p.Root}, p.Segments...)
	return CanonicalScheme + ":" + p.Type + ":" + strings.Join(all, ":") + "#data", nil
}

// ParseNodeRevUrnV2 parses and END-ANCHORED-decomposes a hrn:noderev URN (#696).
// The LAST atom is the revision id; the FIRST post-root atom is the memory slug;
// everything between is the variable-length, opaque node loc.
func ParseNodeRevUrnV2(input string) (ParsedNodeRevURNV2, error) {
	p, err := ParseUrnV2(input)
	if err != nil {
		return ParsedNodeRevURNV2{}, err
	}
	if p.Type != "noderev" {
		return ParsedNodeRevURNV2{}, &ParseError{Input: input, Reason: ReasonInvalidSegmentShape}
	}
	memory := p.Segments[0]
	rev := p.Segments[len(p.Segments)-1]
	loc := strings.Join(p.Segments[1:len(p.Segments)-1], ":")
	return ParsedNodeRevURNV2{Scheme: "hrn", Type: "noderev", Root: p.Root, Memory: memory, Loc: loc, Rev: rev}, nil
}
