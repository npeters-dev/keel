# Scope tiers
> Authority: spec    Tier: mixed    Status: draft

## Tier 0: the PoC core (build first)
- Lexer, parser (with error recovery), canonical formatter.
- Arena `Node`, schema table, checker with structured diagnostics.
- `state`, `derived`, `action`, the small expression language.
- UI: `App`, `VStack`, `HStack`, `Text`, `Heading`, `Button`, `IconButton`, `Input`, `Checkbox`, `If`, `For`.
- Types Int, Str, Bool, List, Record, Enum, Action (no Float, no Option). No handler event payloads.
- Style tokens (static, literal only) against ONE built-in default theme. Scales live in theme data, not in Go constants.
- A11y errors that are objective (`:label`, `:alt`) and structure/semantic invariants.
- `build` to HTML + CSS + JS.
- CLI commands with JSON output: `check`, `schema`, `outline`, `inspect`, `patch`, `insert`, `remove`, `move`, `fmt`, `render`, `build`.
- Two example apps: Counter and Todo.
- A tiny manual eval (3-5 tasks) to see whether agents adapt.

## Tier 1: right after the PoC works
- Float, `empty?`, `sort-by`, `any`, `all`, string extras, handler event payloads (`:on-input`, `:on-change`).
- MCP server (thin wrapper over the CLI's JSON; the agent-understanding layer comes here).
- Custom themes, `:extends`, scoped/switchable `:theme`, contrast check.
- Reactive style props (enumerable expressions).
- Warning severity and heuristic a11y rules; `check --strict`.
- `touched` path reporting from mutating tools.
- `dev` live-reload server.
- Full eval harness, `keel spec` (compact spec for agents).
- Intrinsic layout extras (`Grid :min-col`).

## Tier 2: design only
- User-defined components (stateless first), `extern` boundary, theme contract.
- Standard library, async/effects, routing, SSR, Go-side evaluator (`simulate`/prerender), variants/responsive props, optional reader sugar.
