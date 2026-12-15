# Open questions
> Authority: informational    Tier: mixed    Status: draft

## Open
1. Contrast check: error or warning; Tier 1 timing.
2. Whether handlers may read `derived` (on-demand evaluation) or only `state`. Leaning: allow.
3. Names: UI `If`/`For` vs expression `if` differ only by case. Consider distinct names (`Show`/`Each`) if agents confuse them.
4. Formal typing rules and equality semantics edge cases.
5. Language version: optional on input with `fmt` always emitting it (current proposal); revisit if it feels like noise or if strictness argues for mandatory.
6. `:text` on text-bearing nodes: confirm `Text`, `Heading`, `Button` (label vs text) prop naming in the schema.

## Resolved
- Schema table format, Tier 0 catalogue and diagnostics catalogue: written ([compiler/schema-table.md](compiler/schema-table.md), [language/catalogue.md](language/catalogue.md), [language/diagnostics.md](language/diagnostics.md)).
- Default theme values: drafted ([language/styles-and-themes.md](language/styles-and-themes.md)).
