# Diagnostics
> Authority: spec    Tier: mixed    Status: draft

## Diagnostic format (agent contract)

```json
{
  "code": "E0102",
  "severity": "error",
  "path": "App/VStack[0]/Button[0]",
  "span": {"start": 66, "end": 74, "line": 1, "col": 67, "endLine": 1, "endCol": 75},
  "message": "Button has no prop :onclick",
  "found": ":onclick",
  "legal": [":id", ":label", ":disabled", ":on-click", ":padding", ":margin", ":w", ":h", ":grow", ":bg", ":radius", ":elevation", ":note"],
  "fix": {
    "kind": "rename",
    "message": "did you mean :on-click?",
    "prop": ":onclick",
    "suggestion": ":on-click",
    "edits": [{"start": 66, "end": 74, "text": ":on-click"}]
  }
}
```
`span` holds byte offsets (`start`, `end`) and 1-based line and column (columns count code points). `fix.edits` replace byte ranges of the source and make a fix machine-applicable; `fix.message` is the same advice in words.
- Stable error codes; machine-applicable `fix` where possible.
- Legal values (props, enums, token keys) are queryable via `keel schema`, so agents need not guess.
- Parser error recovery is a requirement: for unbalanced parens report the opening position and the expected closers, and suggest the insertion. Unknown props/kinds list the legal alternatives. Lexical errors (`t.done`) suggest the uniform form.

## Catalogue (Tier 0)

Codes are assigned once and never reused. They live in `internal/diag/catalog.go` as data (code, default severity, title); the message and fix of each code are built by a constructor in `internal/diag`. `keel schema --diagnostics` dumps the catalogue so agents can look codes up. Every diagnostic carries `code severity path span message` plus, when relevant, `expected found legal fix`. `legal` is the list of alternatives drawn from the schema table.

| Range | Area |
|---|---|
| E00xx | Lexical and parse |
| E01xx | Structure (schema conformance) |
| E02xx | Types and references |
| E03xx | Tokens and themes |
| E04xx | Reactivity and writes |
| A01xx | Accessibility |

| Code | Meaning | Notes |
|---|---|---|
| E0001 | Unexpected character | |
| E0002 | Unterminated string | |
| E0003 | Dot in identifier | `fix`: `(field t done)` |
| E0004 | Unclosed `(` | reports opening position and expected closers; `fix`: insert `)` |
| E0005 | Unexpected `)` | |
| E0006 | Expected a head identifier after `(` | covers `()` and `((` |
| E0007 | Keyword without a value | |
| E0008 | Prop after child | props must precede children; `fix`: reorder (`keel fmt` does it and is not blocked by this error) |
| E0009 | Duplicate prop | |
| E0101 | Unknown kind | `legal`: heads allowed in this position; `fix`: rename to the closest legal head. Calls of declared actions are known kinds in expression positions |
| E0102 | Unknown prop | `legal`: the kind's props; `fix`: rename to the closest legal prop. When that prop is a required one that is missing, E0103 is not reported for it: a misspelled prop is one mistake |
| E0103 | Missing required prop | |
| E0104 | Node not allowed in this position | a child slot or a prop value; `legal`: what the position accepts (also: a name outside a closed set, such as a token category) |
| E0105 | Too few children | |
| E0106 | Too many children | |
| E0107 | Children out of order | the child is accepted by an earlier slot, e.g. a declaration after the UI root or `else` before `then`; it still counts toward that slot |
| E0108 | File structure violation | the top level must be an optional `keel`, then `type`/`theme`, then exactly one `App`; stray nodes and wrong order are reported here |
| E0109 | Duplicate `:id` | |
| E0110 | Duplicate declaration name | |
| E0201 | Type mismatch | `expected` / `found`; also covers Action used in a value position, a value used where an Action is expected, and Int-range violations |
| E0202 | Unresolved reference | `legal`: names in scope; a bare name that is a variant of the expected enum gets the fix `(sym name)` |
| E0203 | Field access on a non-record | |
| E0204 | Unknown field | `legal`: the record's fields |
| E0205 | Non-exhaustive `match` | lists missing variants |
| E0206 | Unknown variant in `sym` | `legal`: the enum's variants |
| E0207 | Literal required | `:init`, `:level`, token keys and values |
| E0208 | Empty `list`, `record` or `sym` without an expected type | the message says where such a literal can be used |
| E0210 | `fmt` placeholder count mismatch | |
| E0211 | Value not displayable by `fmt` | lists and records; Int, Str, Bool and enum values are displayable |
| E0212 | Wrong argument count for an action call | |
| E0213 | Record literal missing a field | lists the missing fields; extra fields are E0204 |
| E0215 | Duplicate match case | the variant is already covered |
| E0301 | Token key not in the theme's scale | `legal`: scale keys |
| E0302 | Wrong token form | Int given where sym expected, or the reverse; a bare name where `(sym name)` is needed (`fix`: wrap it) |
| E0311 | Invalid token value | the value cannot be written into a CSS declaration: empty, or contains `;` `{` `}` `<` `>` or a line break |
| E0401 | Path not writable | message names the reason (e.g. `:each` is not a `where`/`sort-by` chain over a state list) |
| E0402 | `:bind` on a `For` key field | |
| E0403 | `For :key` must be a plain field path | |
| E0404 | Cycle in `derived` | lists the cycle |
| E0405 | Cycle between `action`s | lists the cycle |
| E0406 | Record lacks the key field (`id` or `:by`) required by `remove` / `next-id` / write-through | |
| A0101 | Missing accessible name | interactive kind lacks `:label`; reported by the structure pass in place of E0103 |
| A0102 | Interactive element nested inside another | cannot occur in Tier 0 (interactive kinds take no children); reserved |

In Tier 0 every diagnostic is an error.

Diagnostics come in stages, but a stage no longer hides the next one. Parse errors (E00xx) stop the type pass; the structure pass still runs on the partial tree. Structure errors (E01xx, A01xx) do not stop it: the type pass checks everything that is free of them and skips the declarations, expressions and UI nodes that contain one (they are already reported), so one run shows every error. Where the structure pass rejected a node without looking inside it (an unknown kind, a node that is not allowed where it sits), nothing below that node is checked. A skipped declaration keeps its name with the type `invalid`, which matches everything, so uses of it do not cascade into more errors; a literal that needs an expected type (E0208) stays quiet when that type is `invalid`. A result says what was skipped: `skipped: ["types"]` after parse errors (the type pass did not run) and `skipped: ["types-partial"]` after structure errors (it skipped the parts with errors), see [../agent-interface.md](../agent-interface.md). One mistake yields one diagnostic wherever possible: an expression with an error has the internal type `invalid`, and a rejected child does not also count as a missing one.

## Warnings (Tier 1)
- A diagnostic has severity `error` or `warning`. The default severity of each code lives in the catalog.
- `check --strict` (input `strict: true`) treats warnings as failures: `ok` is false if any warning exists.
- Warnings never block a mutating op; only errors do.

## Explain data (Tier 1)
A catalog entry will carry `Explain{Meaning, Causes, FixExample}`, served by the `explain` op and the `keel://diagnostic/<code>` MCP resource, with a test that requires it for every code. Today an entry is a severity and a title.

## Planned (Tier 1)
Not part of the Tier 0 catalogue; codes are assigned now and never reused.

| Code | Meaning | Notes |
|---|---|---|
| W0101 | Heading level skips | e.g. `h1` then `h3` |
| W0102 | Page has no `h1` | |
| W0103 | Page has more than one `h1` | |
| W0201 | Unused declaration | `state`, `derived` or `action` never referenced; parameters excluded |
| E0214 | `event` used outside a handler | Track C (event payloads) |
| E0303 | Unknown theme | `:extends` target or `:theme` value; `legal`: declared themes |
| E0304 | `:extends` cycle | lists the cycle |
| E0305 | Color token is not a hex literal | `#rgb` or `#rrggbb` only in Tier 1 |
| E0306 | Contrast pair references an undefined color role | |
| E0310 | Contrast below the required level | message carries the measured ratio and the level |
| E0320 | Style value not statically enumerable | names the offending sub-expression |
| E0407 | State written outside its store | Tier 2, proposed in [../future/stores.md](../future/stores.md); names the owner and the actions that could write it |

## Op errors (not diagnostics)
Failures of the operation itself (stale source, path outside the project root, no node at a path, invalid input) are not diagnostics. They use the `K` codes in [../agent-interface.md](../agent-interface.md).
