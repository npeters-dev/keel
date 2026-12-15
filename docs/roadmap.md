# Roadmap
> Authority: informational    Tier: mixed    Status: draft

Status of the Tier 0 build order. Step-level implementation detail is kept outside the repo while a step is active and is removed when the step completes; this file tracks status only.

**Current: Tier 0 is done; next is Tier 1** (see below)

## Tier 0
- [x] 1. Lexer, parser (with error recovery), canonical formatter. Tests: parse -> fmt -> parse equality; golden files.
- [x] 2. Arena, schema table, structure pass (`keel check`, `keel schema`).
- [x] 3. Theme loader (embedded default theme as Keel data) behind a single scale interface.
- [x] 4. Type checker with diagnostics.
- [x] 5. Codegen for Counter: HTML, atomic CSS, signal runtime. End-to-end.
- [x] 6. `For`, `If`, derived, keyed lists, actions: Todo.
- [x] 7. Engine layer (`internal/engine`, op registry, envelope, op trace) then thin CLI adapters; ops `check schema outline inspect patch insert remove move write fmt render build` (and later `fix`).
- [x] 8. Mini eval: 3-5 tasks run with an agent against the CLI; findings go to [pressure-log.md](pressure-log.md).

## Tier 1 (after the PoC works)
Order: A2, A3 + A4, A5, B, A6, then C as evidence arrives. See [scope.md](scope.md).

### Track A: tooling
- [ ] A2. Warnings, `check --strict`, `touched` paths
- [ ] A3. MCP server (`explain`, resources, instructions)
- [ ] A4. `keel spec` and generated catalogue
- [ ] A5. Eval harness (none vs CLI vs MCP)
- [ ] A6. `keel dev`
- [ ] A7. Build modes: readable split dev output, prod build, drift check ([future/build-modes.md](future/build-modes.md))

### Track B: theming
- [ ] B1. Theme resolution (`:extends`) and contrast check
- [ ] B2. Enumerable value sets
- [ ] B3. Reactive style props
- [ ] B4. Scoped and switchable `:theme`
- [ ] B5. CSS and runtime for themes
- [ ] B6. `inspect` and docs for themes

### Track C: language growth (gated by the pressure log)
- [ ] Float
- [ ] `sort-by`, `any`, `all`, `empty?`
- [ ] String extras
- [ ] Handler event payloads
- [ ] `Grid :min-col`

## Tier 2 (design only, not scheduled)
- User-defined components and `extern` ([future/components-and-extern.md](future/components-and-extern.md))
- Stores ([future/stores.md](future/stores.md)) and routing ([future/routing.md](future/routing.md)); first step is a multi-screen stress-test app with the current language
