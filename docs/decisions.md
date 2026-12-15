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
