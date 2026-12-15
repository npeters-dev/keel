# Scope tiers
> Authority: spec    Tier: mixed    Status: draft

## Tier 0: the PoC core (build first)
- Lexer, parser (with error recovery), canonical formatter.
- Arena `Node`, schema table, checker with structured diagnostics.
- `state`, `derived`, `action`, the small expression language.
- UI: `App`, `VStack`, `HStack`, `Text`, `Heading`, `Button`, `IconButton`, `Input`, `Checkbox`, `If`, `For`.
- Types Int, Str, Bool, List, Record, Enum, Action (no Float, no Option). No handler event payloads.
- Style tokens (static, literal only) against ONE built-in default theme. Scales live in theme data, not in Go constants.
- A11y errors that are objective (an accessible name for interactive kinds, `:label`) and structure/semantic invariants.
- `build` to HTML + CSS + JS.
- The engine layer (`internal/engine`: Project, op registry, envelope, op trace) with thin CLI adapters and JSON/text output. Ops: `check`, `schema`, `outline`, `inspect`, `patch`, `insert`, `remove`, `move`, `write` (transactional whole-file create/replace), `fix` (apply the diagnostics' fix edits), `fmt`, `render`, `build`.
- Example apps: Counter and Todo (and later a Kanban board written by an agent, see [../eval/run-2.md](../eval/run-2.md)).
- A tiny manual eval (3-5 tasks) to see whether agents adapt. Done: [../eval/README.md](../eval/README.md).

## Tier 1: right after the PoC works

Tier 1 is split into three tracks. Order: A (tooling), then B (theming), then C (language growth, gated).

### Track A: tooling (not gated by the pressure log)
- Warning severity and heuristic a11y rules (`W` codes); `check --strict`; `touched` path reporting from mutating tools.
- MCP server (hand-rolled stdio JSON-RPC): tools from the op registry, `explain`, resources, server instructions.
- `keel spec` (compact spec generated from the schema table plus embedded rules text); generated `language/catalogue.md`.
- Full eval harness driven by the op trace: none vs CLI vs MCP. See [eval-harness.md](eval-harness.md).
- `keel dev`: live-reload server with an error overlay and the `/api/<op>` endpoint.
- Build modes (idea, see [future/build-modes.md](future/build-modes.md)): a readable dev build split into several files, a minified prod build, stable generated names, source maps and `keel build --check`. Committing artifacts stays the user's choice.

### Track B: theming
- Custom themes and `:extends`; contrast check (an error); scoped and switchable `:theme` on any UI node.
- Enumerable value sets (a shared static analysis) and reactive style props built on it.

### Track C: language growth (gated by the pressure log)
Each item enters only through [growth-policy.md](growth-policy.md), with a recorded need:
- Float, `empty?`, `sort-by`, `any`, `all`, string extras (`concat len upper lower contains`).
- Handler event payloads (`:on-input`, `:on-change`).
- Intrinsic layout extras (`Grid :min-col`).

## Tier 2: design only
- User-defined components (stateless first), `extern` boundary, theme contract ([future/components-and-extern.md](future/components-and-extern.md)).
- Stores: a named group of state, derived values and actions whose state only its own actions write ([future/stores.md](future/stores.md)). Persistence, reset and stores in separate files follow.
- Routing: the URL bound to an enum state, typed route parameters, a `Link` kind and an exhaustive UI `Match` ([future/routing.md](future/routing.md)). Hash mode first.
- Standard library, async/effects, SSR, Go-side evaluator (`simulate`/prerender), variants/responsive props, optional reader sugar.

Stores and routing were considered for Tier 1 and placed in Tier 2 (2026-12-15): Tier 1 already holds the tooling, the eval with a baseline and theming, and the baseline experiment is the first test of the thesis. Both stay design only until a multi-screen stress-test app built with today's language shows what it needs; the designs are written so that this evidence shapes them.
