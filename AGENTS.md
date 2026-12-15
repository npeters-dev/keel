# AGENTS.md

Keel is an AI-first, strictly typed UI intermediate representation. `.keel` source (S-expression nodes, no syntactic sugar) compiles to vanilla HTML, atomic CSS and reactive JS. It is a proof of concept: the goal is to show that an agent can read, write and patch UIs more reliably through one uniform, strictly typed representation with structured diagnostics.

Status: Tier 0 is done (steps 1-8) (lexer, parser, canonical formatter, schema table, structure pass, theme loader, type checker, full code generation, and the engine layer: ops `check schema outline inspect patch insert remove move write fmt render build` with the `keel` command line as a thin adapter; the mini eval ran, see `eval/run-1.md`); Tier 1 is next. Update this line as the roadmap advances.

## Read first
1. [docs/README.md](docs/README.md) (index and reading order)
2. [docs/scope.md](docs/scope.md) (what is Tier 0, 1, 2)
3. [docs/roadmap.md](docs/roadmap.md) (current build step)
4. [docs/language/rules.md](docs/language/rules.md) (the language contract)

## The rules of Keel
1. Source is a sequence of nodes. A node is an atom or `(Head prop* child*)`.
2. Atoms: Int, Str, `true`, `false`, Ident, Keyword (`:name`). (Float arrives in Tier 1.)
3. A prop is `:key node`. All props come before all children. Prop keys are unique per node.
4. Head is an Ident. A capitalized head is a UI node or type constructor; a lowercase head is a declaration, form or function.
5. An Ident is a reference to a name in scope, unless the schema marks that slot as a Name (declaration names, `:as`, field names, enum variants in a type).
6. Scope is explicit: iteration and query forms always name their item with `:as`. There is no implicit item.
7. Enum and non-numeric token values are `(sym name)`. Numeric tokens are plain Ints.
8. Every node accepts optional `:id` (stable address) and `:note` (a Str; this is the only comment mechanism).
9. A file may start with `(keel :version N)`; the formatter always emits it. Absent means the current version.
10. The schema table says, per Kind, which props (required/optional, typed) and which children are allowed. Nothing else is legal.

Founding rule: no sugar. The language is written for agents, not humans; it needs strict, easy rules, not readability tricks.

## Repo map
- `docs/`: design and specs (source of truth; see the index).
- `examples/`: `counter.keel`, `todo.keel` (the milestones), `kanban.keel` (written by an agent that had only the docs and the CLI; kept as it came, see `eval/tasks/kanban`); all are golden-test inputs.
- Go layout (module `github.com/npeters-dev/keel`): `cmd/keel`, `internal/{diag,syntax,ir,format,schema,path,check,theme,gen,runtime,engine,cli,archtest,doctest,testutil}`; Tier 1 adds `mcp`, `dev`, `spec` and `cmd/keel-eval`. `eval/` holds the eval tasks, their behavior scripts and the run reports; `testdata/` the golden files and the fake DOM. Pipeline packages never import `engine`; `cli`, `mcp` and `dev` import only `engine` (enforced by `internal/archtest`). See [docs/compiler/architecture.md](docs/compiler/architecture.md).

## Commands
```
go build ./...
go test ./...
go vet ./...
gofmt -l .
KEEL_UPDATE_GOLDEN=1 go test ./...   # regenerate goldens; review the diff
```

## Workflow
- Work one roadmap step at a time; tick it in `docs/roadmap.md` when it completes.
- Write the golden test first.
- Code and docs change together. If you change the language, update `docs/` and `examples/` in the same change.
- Adding or changing a language form follows [docs/growth-policy.md](docs/growth-policy.md); log ceilings in [docs/pressure-log.md](docs/pressure-log.md).
- The schema table is data only; behavior is referenced by hook name and dispatched through registries, never through a growing type switch.
- Go stdlib only in Tier 0 unless the user agrees to a dependency.
- Conventions: [docs/conventions.md](docs/conventions.md).

## Version control
This repo uses jj. Never commit, push or change bookmarks without asking the user first, even if the change itself was already approved.

## Do not
- Add sugar of any kind (quote marks, `{}`/`[]` literals, `.field` access, implicit scope, comment syntax).
- Add language forms without evidence in the pressure log.
- Hand-edit generated docs.
