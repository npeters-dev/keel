# Diagnostics
> Authority: spec    Tier: 0    Status: draft

## Diagnostic format (agent contract)

```json
{
  "code": "E0102",
  "severity": "error",
  "path": "App/VStack[0]/HStack[0]/Button[0]",
  "span": {"line": 14, "col": 7, "endCol": 62},
  "message": "on-click expects Action, got Int",
  "expected": "Action", "found": "Int",
  "fix": {"kind": "replace-prop", "prop": ":on-click", "suggestion": "(set count (+ count 1))"}
}
```
- Stable error codes; machine-applicable `fix` where possible.
- Legal values (props, enums, token keys) are queryable via `keel schema`, so agents need not guess.
- Parser error recovery is a requirement: for unbalanced parens report the opening position and the expected closers, and suggest the insertion. Unknown props/kinds list the legal alternatives. Lexical errors (`t.done`) suggest the uniform form.

## Catalogue (Tier 0)

Codes are assigned once and never reused. They live in `internal/diag/catalog.go` as data: code, default severity, message template, and the name of an optional `fix` generator. `keel schema --diagnostics` dumps the catalogue so agents can look codes up. Every diagnostic carries `code severity path span message` plus, when relevant, `expected found legal fix`. `legal` is the list of alternatives drawn from the schema table.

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
| E0008 | Prop after child | props must precede children; `fix`: reorder |
| E0009 | Duplicate prop | |
| E0101 | Unknown kind | `legal`: heads allowed in this slot |
| E0102 | Unknown prop | `legal`: the kind's props |
| E0103 | Missing required prop | |
| E0104 | Child not allowed in this slot | `legal`: slot's accepted kinds |
| E0105 | Too few children | |
| E0106 | Too many children | |
| E0107 | Children out of order | |
| E0108 | Declaration after the UI root, or file structure violation | |
| E0109 | Duplicate `:id` | |
| E0110 | Duplicate declaration name | |
| E0201 | Type mismatch | `expected` / `found`; also covers Action used in a value position |
| E0202 | Unresolved reference | `legal`: names in scope |
| E0203 | Field access on a non-record | |
| E0204 | Unknown field | `legal`: the record's fields |
| E0205 | Non-exhaustive `match` | lists missing variants |
| E0206 | Unknown variant in `sym` | `legal`: the enum's variants |
| E0207 | Literal required | `:init`, `:level`, token values |
| E0208 | Empty `list`/`record` without expected type | |
| E0210 | `fmt` placeholder count mismatch | |
| E0211 | Value not displayable by `fmt` | |
| E0212 | Wrong argument count for an action call | |
| E0213 | Record literal missing a field | lists the missing fields; extra fields are E0204 |
| E0301 | Token key not in the theme's scale | `legal`: scale keys |
| E0302 | Wrong token form | Int given where sym expected, or the reverse |
| E0401 | Path not writable | message names the reason (e.g. `:each` is not a `where`/`sort-by` chain over a state list) |
| E0402 | `:bind` on a `For` key field | |
| E0403 | `For :key` must be a plain field path | |
| E0404 | Cycle in `derived` | lists the cycle |
| E0405 | Cycle between `action`s | lists the cycle |
| E0406 | Record lacks the key field (`id` or `:by`) required by `remove` / `next-id` / write-through | |
| A0101 | Missing accessible name | interactive kind lacks `:label` |
| A0102 | Interactive element nested inside another | |

Warnings are a Tier 1 concept. In Tier 0 every diagnostic is an error.
