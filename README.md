# urn-lib-go

Hadron URN compose / parse / normalize for Go.

Paired with [`urn-lib-js`](https://github.com/hadron-memory/urn-lib-js). Both
implementations run the **same conformance corpus** (`fixtures/corpus.json`) —
the corpus is the contract, so the two languages cannot drift. This exists to
replace the copy-pasted URN parsers that had already drifted across
hadron-server / portal / docs / cli (hadron-server#239, #693).

## Status

**Increment 1 — v1-parity core.** Ports the pure, self-contained slice of
`hadron-server/src/lib/urn.ts` verbatim, behind the shared corpus:

- **scheme** — `HasSchemePrefix`, `NormalizeScheme`, `CanonicalScheme`, `LegacyScheme`
- **registry** — the locked type registry (`CoreTypes`, `RoleMarkers`, reserved slugs, …)
- **normalize** — `NormalizeUrnForLookup`, `LegacyMemoryUrnToCanonical`, `AgentSlugFromUrn`
- **slug** — `ValidateAtomShape`, `ValidateUserSlug`, `ValidateOrgSlug`, `DeriveSlugFromName`
- **legacy** — `ParseUrnInput`, `FormatUrn`, `ValidateUrnType` (the pre-021 surface)
- **parser** — `ParseUrn` (the canonical-form parser, D11 cats 1 + 4), `IsParserCanonical`, `ToParserCanonical`
- **compose** — `FormatCanonicalUrn`, `ComposeNodeUrn`, `ComposeEdgeUrn`
- **errors** — `ParseError` + the machine-stable `Reason` codes

Not yet ported (later increments, gated by the same corpus): the **qualification**
family (`AssertFullyQualifiedUrn`, `SplitNodeUrn`) and the install/migration
helpers, then the **grammar-v2 flat forms** (hadron-server#694).

## Usage

```go
import urn "github.com/hadron-memory/urn-lib-go"

urn.NormalizeUrnForLookup("acme.com::specs::cor:urn") // "acme.com:specs:cor:urn"

if err := urn.ValidateOrgSlug("Acme.com"); err != nil {
    var pe *urn.ParseError
    if errors.As(err, &pe) {
        fmt.Println(pe.Reason) // "slug-not-lowercase"
    }
}
```

## The conformance corpus

`fixtures/corpus.json` is a synced copy of the canonical corpus in `urn-lib-js`.
Each case is `{ fn, in, out?, throws? }`; `corpus_test.go` runs every case.
**Add behavior by adding a corpus case**, not by editing a test in one language.

```bash
go test ./...
```

<a id="actions"></a>

## Event codes (grammar v2)

`hrn:eventcode:<root>:<agent-slug>:<code>` has exactly two segments after the root,
keyed on the Team Agent (cor:urn:010:01). Use `ComposeEventCodeUrnV2`; it parses
through `ParseUrnV2`, renders its own `eventcode` display badge and normalizes a
legacy `urn:` prefix to `hrn:`. The code follows the shared atom rule (a dotted
code such as `task.finish.open-children` is valid, at most 64 characters). It has
no v1 equivalent; `ParseUrn` rejects it with `unknown-type`.

The type was called `action` before corpus v26. `hrn:action:…` is never accepted
or normalized as a legacy spelling of `eventcode`: `action` is no longer a
registered type (the word stays reserved for grants), so the string is refused
like any unregistered type word (`unknown-type`; the unknown chip in
`ParseDisplayUrn`).

## App events (grammar v2)

`hrn:appevent:<root>:<app-slug>:<event-id>` has exactly two segments after the root,
keyed on the App (cor:urn:010:01). Use `ComposeAppEventUrnV2`; it parses through
`ParseUrnV2`, renders its own `appevent` display badge and normalizes a legacy `urn:`
prefix to `hrn:`. The event id follows the shared atom rule (at most 64 characters);
`#data` is refused. It is v2-only and has no v1 equivalent; `ParseUrn` rejects it with
`unknown-type`.

## Grants (grammar v2)

`hrn:grant:<root>:<app-slug>:<grant-id>` has exactly two segments after the root,
keyed on the App (cor:urn:010:01). Use `ComposeGrantUrnV2`; it parses through
`ParseUrnV2`, renders its own `grant` display badge and normalizes a legacy `urn:`
prefix to `hrn:`. The grant id follows the ordinary atom charset and length rules
(at most 64 characters), without a UUID-only restriction; `#data` is refused.

Current behavior: the v1 `ParseUrn` registry does not include `grant`, so it
returns `unknown-type`. The greenfield-v2-only policy remains Proposed in the
spec; this records the library's current behavior, not a ruled v1 rejection.
Org-scoped grants and PrincipalGrant rows are outside this shape.

## App keys (grammar v2)

`hrn:appkey:<root>:<app-slug>:<key-id>` addresses one credential of an App
(cor:urn:010:01, App key row; Decided, Holger 2026-11-26, answer A on
hadron-server#4528). It has exactly two segments after the root, like
`hrn:grant`. Use `ComposeAppKeyUrnV2` with the key's id; it parses through
`ParseUrnV2`, renders its own `appkey` display badge, normalizes a legacy
`urn:` prefix to `hrn:` and refuses a `#data` fragment. The key id follows the
ordinary atom charset and length rules (at most 64 characters) — the server's
Prisma default is a cuid and its client extension mints its own ids, so more
than one shape exists and no id format is matched. The leaf is never the key's
label, preview or hash; the URN is computed, not stored, so renaming the App
re-addresses every key (old spellings keep resolving through the App's rename
alias, `cor:urn:030:01`), so persist the **key id**, not the URN string. The word `appkey` was already in the v2 type list
before this release (reserved), so what this change adds is the arity rule,
the typed composer and the display badge. Current behavior: the v1 `ParseUrn`
registry does not include `appkey`, so it returns `unknown-type`.

## AI service configs (grammar v2)

`hrn:aiconf:<root>:<owner-kind>[:<owner-slug>]:<name>`: the kind word after the
root decides the arity. `org` takes exactly two segments (`hrn:aiconf:acme.com:org:default`),
`app` and `agent` exactly three (`hrn:aiconf:acme.com:app:mealplan:default`); any
other kind word is refused as `invalid-segment-shape`, including `server`, because a
HadronServer owner has no URN form. Under the reserved roots `server` and `platform`
the type takes exactly one part, the name (`hrn:aiconf:server:default`). Build one
with `ComposeUrnV2("aiconf", root, ...)`; a name ending in `-` or `_` is refused as an
invalid atom. Whether the kind matches the config's real owner is resolution, in hadron-server.

## Secrets (grammar v2)

Two shapes, decided by arity: the flat `hrn:secret:<root>:<name>` (org or user
root plus one name; `hrn:secret:acme.com:app` is a flat secret named `app`) and the
App shape `hrn:secret:<root>:app:<app-slug>:<name>` with the literal lowercase
`app` marker (`APP`, `memory`, `org`, `agent`, `user` there name no shape). Two
parts, and any other longer form, are `invalid-segment-shape`; slug and name follow
the ordinary atom rules; a reserved root (`server`, `platform`, any case) never takes
the App shape. Build with `ComposeSecretUrnV2` / `ComposeAppSecretUrnV2`; tell the
shapes apart with `ParseSecretUrnV2` (`OwnerKind` `app` with `AppSlug`, or `root`)
instead of re-deriving the arity. `ParseSecretUrnV2` refuses a well-formed URN of
another type as `wrong-type`. The superseded v1 `::` App/memory spelling
(`hrn:secret:<root>::<app|memory>:<slug>::<name>`) is refused by `ParseUrn`, never
normalized; the v1 spellings of the flat shape stay accepted.

## Tickers and agent tasks (grammar v2)

`hrn:ticker:<root>:<app-slug>:<ticker-slug>` and
`hrn:agenttask:<root>:<app-slug>:<handle>` each have exactly two segments after
the root. Use `ComposeTickerUrnV2` with the ticker's permanent derived slug and
`ComposeAgentTaskUrnV2` with the task's handle, emitted lower case (ruling
0278): the URN is computed at read time from org, App and handle, entirely in
lower case, so `AT3.405` composes as `…:at3.405`. Both parse through
`ParseUrnV2`, render their own display badge, and normalize a legacy `urn:`
prefix to `hrn:`. They have no v1 equivalent; `ParseUrn` rejects them with
`unknown-type`.

Task handles follow the shared URN atom rule (letters/digits, dots, underscores
and hyphens, at most 64 characters) and are task-scoped and permanent (ruling
0065). A 32-hex or cuid id is valid in the handle leaf; root-name registration
restrictions do not apply to that leaf. Parse stays case-insensitive and keeps
the leaf verbatim; the lower-case form is the composer's emission, not a parse
normalization. That emission fold is ASCII-only (A–Z): a handle containing a
non-ASCII character — U+212A (KELVIN SIGN) or U+0130, say — is left as typed
and refused by the atom charset, exactly as before the ruling and identically
in urn-lib-js; the shared corpus (v25) pins both inputs as `invalid-charset`.
A Unicode-aware lower-case would fold both to plain ASCII here while urn-lib-js
answers differently for U+0130, so the two libraries would disagree.

## Federation: `<urn>@<instance>` is refused (reserved, not built)

`@` is reserved as the cross-server delimiter (`cor:urn:010:02`): `<urn>@<instance>`
names an entity on an off-federation server. Resolving it is later work, so a
complete URN followed by `@<instance>` is refused with the typed reason
`federation-not-supported` (`ReasonFederationNotSupported`, offending segment
`@<instance>`). It is never parsed, and the suffix is never stripped back to a
local URN:

```go
urn.ParseUrn("hrn:node:acme.com:mem:loc@other.example")   // ReasonFederationNotSupported
urn.ParseUrnV2("hrn:user:holger@other.example")           // ReasonFederationNotSupported
urn.ParseUrn("hrn:mem:a@b:slug")                          // "unknown-type", as before
urn.ParseUrnV2("hrn:secret:acme.com:app:ops:ke@y")        // "invalid-charset", as before
```

The URN is the text before the **last** `@` (a v1 URN may carry an `@<handle>`
owner), judged by the same function: `ParseUrn` takes either grammar,
`ParseUrnV2` and its typed parsers take flat v2 only. The instance must be a
dotted hostname (two or more labels of letters, digits and inner hyphens, 1-63
characters each). Anything else keeps the reason it had before, and no accepted
input changes.

The boundary gate refuses the same inputs. `AssertFullyQualifiedUrn`, and
`SplitNodeUrn` / `SplitEdgeUrn` (which call it), return a `*NotQualifiedError`
whose `ParseCause` is the federation refusal; `Unwrap` exposes it, so
`errors.As` reaches the `*ParseError` through the qualification error. A bare
input (no `hrn:` prefix) is judged as the expected type. The gate also
refuses, with the same cause, when it would itself accept the text before the
last `@` for the expected type and the suffix is a dotted hostname, even where
`ParseUrn` refuses that text (for example `@holger:notes@other.example`). The
grammar allows one suffix: an input with stacked suffixes is refused with no
`ParseCause`. A suffix that is not a hostname keeps the answer it had before:

```go
err := urn.AssertFullyQualifiedUrn("hrn:node:acme.com:mem:loc@other.example", "node")
var qe *urn.NotQualifiedError // errors.As(err, &qe) is true
var pe *urn.ParseError        // errors.As(err, &pe) is true; pe.Reason == ReasonFederationNotSupported
```

`ParseDisplayUrn` renders a chip and validates nothing: it shows a federated
input as given, suffix intact (never stripped).

## Root registration policy

`ValidateOrgSlug` admits dotted and undotted organization names. Both it and
`ValidateUserHandle` reject 32-hex/cuid-shaped roots (`root-id-shaped`) and the
reserved root words `hrn`/`urn` (`reserved-word-slug`). New handles remain
dot-free. Bare-name, lowercase, charset and length checks remain in place.

This is create/rename policy. Generic slug validation, URN parsing and
composition remain lenient so existing stored URNs and ID-shaped task leaves
still round-trip. The obsolete `org-root-not-dotted` reason is retired.

## License

MIT © Baragaun, Inc.
