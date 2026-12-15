# Keel documentation
> Authority: informational    Tier: mixed    Status: draft

Every doc starts with a header line: `Authority` (`spec`, `informational` or `generated`), `Tier` (0, 1, 2 or mixed) and `Status`.

## Reading order
1. [vision.md](vision.md): what Keel is, the founding rule (no sugar), why it helps agents.
2. [scope.md](scope.md): what is in Tier 0 (PoC), Tier 1 and Tier 2.
3. [language/rules.md](language/rules.md): the language contract, lexer, examples. [language/formatting.md](language/formatting.md): the one canonical layout.
4. [language/expressions.md](language/expressions.md): types, built-ins, mutations, actions, writable paths.
5. [language/catalogue.md](language/catalogue.md): every Tier 0 kind with props, children and HTML mapping.
6. [language/styles-and-themes.md](language/styles-and-themes.md): tokens, scales, the default theme, CSS generation.
7. [language/diagnostics.md](language/diagnostics.md) and [language/invariants.md](language/invariants.md): the structured feedback agents get.
8. [compiler/architecture.md](compiler/architecture.md), [compiler/schema-table.md](compiler/schema-table.md), [compiler/runtime.md](compiler/runtime.md), [compiler/codegen.md](compiler/codegen.md): how the compiler is organized and what it emits.
9. [agent-interface.md](agent-interface.md): envelope, operations, CLI/MCP/HTTP, path addressing, op trace.
10. [eval-harness.md](eval-harness.md): how the thesis is measured (Tier 1).

## Process
- [roadmap.md](roadmap.md): build-order status (start here to resume work).
- [decisions.md](decisions.md): settled decisions.
- [open-questions.md](open-questions.md): unresolved items.
- [growth-policy.md](growth-policy.md) and [pressure-log.md](pressure-log.md): how the language grows.
- [conventions.md](conventions.md): code and doc conventions, "how to add a form".

## Future (design only)
- [future/components-and-extern.md](future/components-and-extern.md)
- [future/stores.md](future/stores.md): named groups of state that own their writes (Tier 2 idea)
- [future/routing.md](future/routing.md): the URL bound to an enum state, typed links and an exhaustive UI `Match` (Tier 2 idea)
- [future/build-modes.md](future/build-modes.md): dev and prod builds, readable split output, committing artifacts (Tier 1 idea)

Examples live in [../examples](../examples); the mini eval (tasks, behavior scripts, run reports) in [../eval](../eval/README.md).
