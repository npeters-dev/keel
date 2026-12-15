# Decisions log
> Authority: informational    Tier: mixed    Status: draft

| Area | Decision | Date |
|---|---|---|
| Syntax | No sugar. `(Head :prop value ... child ...)`. See [language/rules.md](language/rules.md). | 2026-12-15 |
| Schema table | Pure data authored as Go literals, exported as JSON (contract for the Rust port). Behavior by hook name from registries; dispatch via registry, never a type switch. See [compiler/schema-table.md](compiler/schema-table.md). | 2026-12-15 |
| Source of truth | `.keel` text + deterministic canonical formatter. No comment syntax, so no trivia: notes are `:note` props and round-trip exactly. | 2026-12-15 |
| Addressing | `:id` prop plus paths; declarations addressed by name (`state:todos`). Arena index is internal only. | 2026-12-15 |
| v1 milestone | Counter + Todo (add, toggle, delete, filter). | 2026-12-15 |
| Components | Tier 2. Design only; reserve syntax and Decl node class. Stateless first. | 2026-12-15 |
| Standard library | Parked. | 2026-12-15 |
| Styles | Token categories fixed by language; scales owned by theme data. Static in Tier 0. Hover/focus/disabled built into primitives. No raw CSS. | 2026-12-15 |
| Themes | Default theme embedded as Keel data (not special-cased in Go). Custom themes Tier 1. Contract designed for, not enforced. | 2026-12-15 |
| Runtime | Static dependency graph, signals, immutable values, batched flush, keyed `For` reconciler, delegated events, client-built DOM from `<template>`s. | 2026-12-15 |
| Enum/token values | `(sym name)`. Numeric tokens plain Int. | 2026-12-15 |
| Item scope | Always explicit via `:as`. No implicit item. | 2026-12-15 |
| Named actions | `(action ...)`: typed, inlined, no closures, no recursion. | 2026-12-15 |
| `do` | Sequential, read-your-writes, single flush at end of handler. | 2026-12-15 |
| `remove` | By key (default `id`), never structural equality. | 2026-12-15 |
| Option type | Deferred. | 2026-12-15 |
| Write-through bindings | Yes, via provenance rule. | 2026-12-15 |
| Verification | Static only. Go-side evaluator is a later extension. | 2026-12-15 |
| Escape hatch | None in PoC; `extern` designed as Tier 2. | 2026-12-15 |
| Growth policy | Small on purpose. Additions are evidence-driven (pressure log), must be nodes, and need a single schema-table definition. Grammar is frozen. See [growth-policy.md](growth-policy.md). | 2026-12-15 |
| Language version | `(keel :version 1)` as the first top-level node. Optional on input (absent = current), always emitted by `fmt`. `keel schema` reports it. | 2026-12-15 |
| IR nodes | Generic: `Head`, ordered `Props`, `Children`. No per-kind Go structs; typed access is derived from the schema table. This is what makes "adding a form = one table entry" true. | 2026-12-15 |
| Parser vs structure | The parser is schema-agnostic and enforces grammar-level rules only. Unknown heads/props, slot arity and order are a separate structure pass driven by the schema table (E01xx). | 2026-12-15 |
| Documentation harness | Design lives in the repo under `docs/` (agent-agnostic markdown, `AGENTS.md` entry point). Step-level implementation detail is kept outside the repo and deleted as steps complete. | 2026-12-15 |
| Engine layer | `internal/engine` sits between the pure compile pipeline and all interfaces: Project, op registry, envelope, op trace, atomic writes. CLI, MCP and dev server are thin adapters; one registry entry yields a CLI command, an MCP tool and an HTTP endpoint. See [compiler/architecture.md](compiler/architecture.md). | 2026-12-15 |
| MCP implementation | Hand-rolled stdio JSON-RPC, no dependencies; protocol revision pinned at implementation time. | 2026-12-15 |
| Tier 1 order | Tooling (Track A), then theming (B), then language growth (C) gated by the pressure log. | 2026-12-15 |
| Spec generation | `keel spec` and MCP resources are generated from the schema table plus a short embedded rules text; `catalogue.md` becomes generated. | 2026-12-15 |
| Dev server feedback | No runtime-error beacon in Tier 1; verification stays static. | 2026-12-15 |
| `write` op | Transactional whole-file create or replace, available from Tier 0 step 7. | 2026-12-15 |
| Int range | -(2^53-1) to 2^53-1, so Go and generated JS agree. | 2026-12-15 |
| Contrast levels | `(contrast :fg :bg :level (sym aa))` with symbols `aa` `aaa` `ui`, not a numeric minimum (no Float before Track C). Violations are errors. | 2026-12-15 |
| Colors in Tier 1 | Hex literals only, so contrast can be computed. | 2026-12-15 |
| Mutations print the whole file | Edits apply to the tree and the whole file is re-printed canonically, re-parsed and fully checked; nothing is written if errors remain. | 2026-12-15 |
| Formatter layout | 80 columns, flat when it fits, leading atom children stay on the head line, props always before children, blank lines only between different top-level heads. See [language/formatting.md](language/formatting.md). | 2026-12-15 |
| `keel fmt` and E0008 | Formatting is the fix for a prop after a child, so `keel fmt` formats files whose only error is E0008. | 2026-12-15 |
| Child matching | Children are matched to slots in order; a child accepted only by an earlier slot is E0107 (and still counts toward that slot), one accepted by a full slot is E0106, one accepted by none is E0104; unknown kinds are E0101 and excluded. File-level violations all use E0108. | 2026-12-15 |
| App is never nested | UI slots always exclude `App`. | 2026-12-15 |
| Token category in themes | `token :category` is a bare identifier from a closed set (a `Name`), not a `(sym ...)`. | 2026-12-15 |
| Expression typing in the table | One `Result` type per expression kind (slots carry parameter types); overloads arrive with Float. | 2026-12-15 |
| Paths | `internal/path`: `Kind[i]` counts all UI siblings, `head[j]` non-UI siblings with the same head, `$k` atoms, `:key` props, `#id` anchors, declarations absolute as `state:todos`. See [agent-interface.md](agent-interface.md). | 2026-12-15 |
| Theme file shape | A theme file is an optional `keel` node and exactly one `theme` node, loaded by `internal/theme`; `default.keel` is the single source of the default values and is kept canonical by a test. | 2026-12-15 |
| Scale interface | `theme.Scale` (name, categories, keys, resolve, reserved contract). The checker defines the interface it consumes itself, so `check` never imports `theme`. | 2026-12-15 |
| Token values | Must be string literals that are safe to write into a CSS declaration (E0311). | 2026-12-15 |
| Token keys | `schema.TokenKey`: an Int step or a symbol; Int categories `space text radius elevation`, symbol categories `extent weight color font`. | 2026-12-15 |
| Staged checking | Parse, then structure, then types. Parse errors stop the type pass (the structure pass still runs on the partial tree). Structure errors do not: the type pass skips what contains them and checks the rest, so one run shows every error (changed after the mini eval; it first ran only on a structurally valid tree). One mistake, one diagnostic. | 2026-12-15 |
| Nominal and structural types | Declared records and enums are compared by name (so they may be recursive); inline ones structurally. | 2026-12-15 |
| Params are copies | An action parameter cannot be written; actions that change a row take the state, not the row. | 2026-12-15 |
| Key field writes | The `For :key` field cannot be written through a row (E0402); the row itself is only written field by field. | 2026-12-15 |
| Type pass outputs | `check.Typed`: Types, Refs, Calls, Deps (per reactive root; none for handlers), DerivedOrder, ForSources. | 2026-12-15 |
| `equality` hook | `=` and `!=` have their own rule so actions cannot be compared. | 2026-12-15 |
| Output files | `index.html` (templates, empty `#app`), `app.css` (theme variables, base styles, used atomic classes sorted), `app.js` (runtime inlined). Client-built DOM. See [compiler/codegen.md](compiler/codegen.md). | 2026-12-15 |
| Event attributes | `data-h-<event>="<n>"` per handler, one delegated listener per used event type on `#app`. | 2026-12-15 |
| Declarative HTML mapping | `HTMLSpec` gained `Content` and `BoolAttrs`, and style-like Bool props carry `CSSTrue`, so simple kinds need no emitter. | 2026-12-15 |
| Registries in codegen | Expressions and actions compile through registries keyed by head; UI kinds with an `Emit` hook through an emitter registry whose names are tested against the schema. | 2026-12-15 |
| Unsupported is loud | Valid programs that use a form generation does not handle yet fail with node paths and write nothing. | 2026-12-15 |
| Division by zero | `div` and `mod` raise `RangeError` at run time. | 2026-12-15 |
| Node-run tests | Generated pages are run in a fake DOM under Node; skipped without node. | 2026-12-15 |
| Scopes | Bindings register their own cleanup; rows and branches are mounted in scopes that are disposed when they leave, so nothing leaks or updates detached nodes. | 2026-12-15 |
| Row access | A row variable is `row<id>.item.v` in bindings and a DOM lookup (`rowOf`) in delegated handlers; in handlers rows that can be written back are read from the source by key, so reads see earlier writes. | 2026-12-15 |
| Write-back | A write to a row field replaces the row with the same key in the source list (`map` + `setIn`). | 2026-12-15 |
| Duplicate keys | A duplicate `For` key raises at run time. | 2026-12-15 |
| IME and Enter | `input` is ignored while composing and applied at `compositionend`; `submit` is Enter and ignores composition. | 2026-12-15 |
| Runtime budget | 3 KB minified (now about 2.5 KB, 1.3 KB gzipped); the old 2 KB line predates the reconciler. | 2026-12-15 |
| Mutation-checked scenarios | A table of 16 deliberate breakages must each make a scenario fail. | 2026-12-15 |
| Committing artifacts | Left to the user: Keel neither requires nor forbids it. This repo ignores `dist/`. Keel provides deterministic output, and (planned) a drift check and readable output for teams that commit it. | 2026-12-15 |
| Dev and prod modes | Direction, not built: a readable multi-file dev build and a minified, tree-shaken prod build from one set of generator chunks. See [future/build-modes.md](future/build-modes.md). | 2026-12-15 |
| Op API | Every op is a registry entry (name, doc, mutates, hand-written input and output JSON Schemas, typed handler); `Project.Call` is the only entry point, so the command line, MCP and HTTP cannot drift. Inputs decode strictly (unknown field = `K0004` listing the legal ones). | 2026-12-15 |
| Mutation checking | Only the new source counts: the edited tree is printed, re-parsed and checked from scratch, and written only if it has no errors. Errors the file had before do not block a patch that fixes it. A file with parse errors cannot be edited. | 2026-12-15 |
| `patch` adds props | A path to a prop that is not set adds it, and `remove` deletes a prop; `insert` adds children, `move` moves children and roots. | 2026-12-15 |
| `diagnosticsOf` | A mutation result says what its diagnostics describe (`result`, `input` or `disk`), since the would-be file is not the file on disk. | 2026-12-15 |
| `fmt -w` | The command line composes `fmt` and `write`; the `fmt` op never writes. | 2026-12-15 |
| `keel parse` | Removed; `outline` with a large depth replaces it. | 2026-12-15 |
| CLI confinement | Paths are confined to `--root` for every interface; only `build -o` of the command line may write elsewhere. | 2026-12-15 |
| Import direction | Enforced by `internal/archtest` (every package must be classified). | 2026-12-15 |
| CLI file argument | Optional for every command except `write`, as in the ops (found by the mini eval). `keel help <command>` shows the flags. | 2026-12-15 |
| Skipped checking | Results carry `skipped: ["types"]` (parse errors) or `["types-partial"]` (structure errors: the parts with errors were skipped). | 2026-12-15 |
| Skipped declarations | A declaration with a structure error keeps its name with the type `invalid` (matches everything); an action call is not checked against it; E0208 stays quiet for an `invalid` expected type. Nodes rejected without being examined are opaque to the type pass. | 2026-12-15 |
| Enum variant hint | E0202 for a bare name that is a variant of the expected enum carries the fix `(sym name)`. | 2026-12-15 |
| Mini eval | Five tasks, one trial each, all passed; run by fresh subagents with a private copy of the docs. It tests the tooling, not the thesis ([../eval/run-1.md](../eval/run-1.md)). | 2026-12-15 |
| Kanban example | `examples/kanban.keel` is exactly what an agent produced from `eval/tasks/kanban/task.md` with only the docs and the CLI, including its repetition; its behavior script doubles as its scenario test. | 2026-12-15 |
| Stores and routing | Tier 2, design only: stores as a named group that owns flat global declarations with one write rule (state written only by its store's actions); routing as the URL bound to an enum state, with typed params, `Link` and a UI `Match`. Placed in Tier 2 because Tier 1 is full and the baseline experiment comes first. | 2026-12-15 |
| Docs are tested | `internal/doctest` runs every full `keel` block of the docs through the checker and requires the catalogue to name every kind and prop of the schema table; the catalogue stays hand-written until Tier 1 generates it. | 2026-12-15 |
| CLI output format | Text by default; JSON with `--format json`; `call` defaults to JSON. Op errors are text on stderr in text mode and `{"error": ...}` on stdout in JSON mode. Decided after four of six eval agents were surprised by JSON off a terminal. | 2026-12-15 |
| `fmt` | Prints source by default; `fmt --check` is a pure exit-code check; `fmt -w` goes through `write`. | 2026-12-15 |
| `fmt` and enums | `fmt` displays an enum value as its variant name. | 2026-12-15 |
| One mistake, one diagnostic | A misspelled required prop gives E0102 with the rename fix and no E0103. | 2026-12-15 |
| `fix` op | Applies the diagnostics' `fix.edits` to the text in rounds (at most 8; overlapping fixes wait for the next round) and then follows the mutation rules: canonical print, check from scratch, write only if no error remains. It lists every fix it applied, and returns the partly fixed source when errors remain. The clean-on-disk guarantee is kept; the alternative (accepting error-reducing mutations) was not chosen. | 2026-12-15 |
| Golden updates | `KEEL_UPDATE_GOLDEN=1 go test ./...` (an environment variable, not a flag). | 2026-12-15 |
| Concurrency | Optimistic via `ifHash` and `sourceHash`; atomic writes. | 2026-12-15 |
