# Roadmap
> Authority: informational    Tier: mixed    Status: draft

Status of the Tier 0 build order. Step-level implementation detail is kept outside the repo while a step is active and is removed when the step completes; this file tracks status only.

**Current: step 1**

## Tier 0
- [ ] 1. Lexer, parser (with error recovery), canonical formatter. Tests: parse -> fmt -> parse equality; golden files.
- [ ] 2. Arena, schema table, structure pass (`keel check`, `keel schema`).
- [ ] 3. Theme loader (embedded default theme as Keel data) behind a single scale interface.
- [ ] 4. Type checker with diagnostics.
- [ ] 5. Codegen for Counter: HTML, atomic CSS, signal runtime. End-to-end.
- [ ] 6. `For`, `If`, derived, keyed lists, actions: Todo.
- [ ] 7. CLI JSON commands: `check schema outline inspect patch insert remove move fmt render build`.
- [ ] 8. Mini eval: 3-5 tasks run with an agent against the CLI; findings go to [pressure-log.md](pressure-log.md).

## Tier 1 (after the PoC works)
- [ ] MCP server
- [ ] Custom themes and contrast check
- [ ] Reactive style props
- [ ] Warnings and `check --strict`
- [ ] `touched` path reporting
- [ ] `dev` live-reload server
- [ ] Full eval harness, `keel spec`
- [ ] Grid and other intrinsic layout extras
- [ ] Float, `empty?`, `sort-by`, `any`, `all`, string extras, handler event payloads
