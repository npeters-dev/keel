# Open questions
> Authority: informational    Tier: mixed    Status: draft

## Open
1. Whether handlers may read `derived` (on-demand evaluation) or only `state`. Leaning: allow.
2. Names: UI `If`/`For` vs expression `if` differ only by case. Consider distinct names (`Show`/`Each`) if agents confuse them.
3. Formal typing rules and equality semantics edge cases.
4. Language version: optional on input with `fmt` always emitting it (current proposal); revisit if it feels like noise or if strictness argues for mandatory.
5. `:text` on text-bearing nodes: confirm `Text`, `Heading`, `Button` (label vs text) prop naming in the schema.
6. Whether mutating ops ever need `allowPreexistingErrors` (today any error in the resulting file blocks the write). The mini eval gave evidence: a file with several errors cannot be repaired one error at a time ([pressure-log.md](pressure-log.md)); decided: the type pass checks the parts free of structure errors and a `fix` op applies the diagnostics' edits, while the "no errors on disk" rule stays; accepting error-reducing mutations remains an option if this proves too strict.
7. Hex-only colors in Tier 1: when to allow `rgb()` or named colors, and how contrast is computed for them.
8. A browser-based baseline for the eval (plain HTML/CSS/JS) and how to run it without third-party dependencies. The fake DOM and the behavior scripts of `eval/tasks` can already judge a page, but the fake DOM implements only what generated code uses.
9. Build modes ([future/build-modes.md](future/build-modes.md)): classic scripts or ES modules in the dev build, whether to split `app.js` into model and view, and how a reviewer's comment on generated code reaches the agent.

10. Stores ([future/stores.md](future/stores.md)): whether `:bind` may target store-owned state or the draft-state pattern is enough, and whether a store needs an explicit public surface.
11. Routing ([future/routing.md](future/routing.md)): reusing `case` for UI cases, the shape of link arguments, what an unknown address does, and whether history mode is a build option.

## Resolved
- Schema table format, Tier 0 catalogue and diagnostics catalogue: written ([compiler/schema-table.md](compiler/schema-table.md), [language/catalogue.md](language/catalogue.md), [language/diagnostics.md](language/diagnostics.md)).
- Default theme values: drafted ([language/styles-and-themes.md](language/styles-and-themes.md)).
- Contrast check severity: an error (E0310); levels are symbols ([language/styles-and-themes.md](language/styles-and-themes.md)).
