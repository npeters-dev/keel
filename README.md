# Keel

Keel is an AI-first, strictly typed UI intermediate representation. You write `.keel` source, a uniform tree of nodes, and the compiler turns it into vanilla HTML, atomic CSS and small reactive JavaScript. There is no virtual DOM and no framework runtime beyond a tiny embedded one.

> **Status: early implementation.** The design is written down in [`docs/`](docs/README.md). The compiler (parser, formatter, schema table, theme, structure and type checker, code generation) works end to end: the Counter, Todo and Kanban examples build to a page and run, and the engine layer exposes the agent operations (`check`, `outline`, `inspect`, `patch`, `insert`, `remove`, `move`, `write`, `fmt`, `render`, `build`, `schema`) through the `keel` command line. A small eval (five tasks, all passed by agents that had never seen Keel) is in [`eval/`](eval/README.md); it tests the tooling, not yet the thesis. This is a proof of concept.

## The idea

When an AI agent builds a web UI today, it juggles three loosely coupled languages (HTML, CSS, JS/TS) plus framework conventions (hooks, utility-class strings, specificity rules). Mistakes are easy to make and hard to diagnose without running a browser.

Keel replaces that with one representation designed for agents to read, write and patch:

- **One grammar.** Everything is a node. Parentheses are the only structure.
- **No sugar.** No quotes, no `{}` or `[]` literals, no `.field` access, no implicit scope, no comment syntax. Strict, easy rules instead of readability tricks.
- **Typed and checked.** A schema table says which props and children each kind allows. The compiler returns structured diagnostics (stable codes, paths, spans, legal alternatives, suggested fixes) so an agent can correct itself deterministically.
- **Inspectable and patchable.** Code is data. An agent can query types, state dependencies, accessibility and styles, and replace a subtree transactionally, without a browser.
- **No framework magic.** Reactivity and layout are explicit edges in the typed IR, so the compiler emits direct, fine-grained DOM updates.

Keel is not meant to be a nicer framework for humans. The claim it tests is that a strict, uniform representation with structured feedback makes agents more reliable at building UIs.

## What it looks like

```keel
(App :title "Counter"
  (state :name count :type Int :init 0)
  (VStack :gap 4 :padding 6
    (Text :size 5 :text (fmt "Count: {}" count))
    (Button :label "Increment" :on-click (set count (+ count 1)))))
```

Every node has the shape `(Head :prop value ... child ...)`. Props come first, then children. Enum and token values are written `(sym name)`; numeric tokens are plain integers. Styles are design tokens (`:gap 4`, `:tone (sym muted)`) resolved through a theme, never raw CSS. See [`examples/`](examples) for the Counter and a Todo app with derived state, named actions, `If`, `For` and write-through bindings.

## Quick start

```
go build -o keel ./cmd/keel
./keel write app.keel <<'END'
(App :title "Counter"
  (state :name count :type Int :init 0)
  (VStack :gap 4 :padding 6
    (Text :text (fmt "Count: {}" count))
    (Button :label "Increment" :on-click (set count (+ count 1)))))
END
./keel check --format text        # diagnostics, or "ok"
./keel build                      # writes dist/index.html, app.css, app.js
./keel help                       # every command; "keel help <command>" for its flags
```

`write` checks and prints the file canonically before it writes, so the file on disk is always formatted and error-free. The output is a compact text form; `--format json` gives JSON, and `keel call <op> <json>` runs any operation with JSON in and out. The language is described in [docs/language/](docs/language/).

## Toolchain

A `keel` CLI with JSON and compact text output, built on an engine layer shared with a later MCP server (`keel mcp`) and dev server (`keel dev`). Every operation is traceable to a JSONL log, which the eval harness uses to measure how agents fare:

| Command | Purpose |
|---|---|
| `check` | Parse and check a file; return structured diagnostics |
| `schema` | Describe the node kinds, props and token keys |
| `outline`, `inspect` | Query the tree: types, dependencies, resolved styles |
| `patch`, `insert`, `remove`, `move` | Transactional structural edits (checked before anything is written) |
| `write` | Transactional whole-file create or replace |
| `fix` | Apply the machine-applicable fixes of the diagnostics, in rounds, and write only if the file is then free of errors |
| `fmt` | Canonical formatting |
| `render`, `build` | Static preview and HTML/CSS/JS output |
| `explain`, `spec` | (Tier 1) Explain a diagnostic code; print the compact language spec for agent context |

## Scope

- **Tier 0 (the PoC):** parser and formatter, schema table, type checker with diagnostics, one built-in default theme, codegen, the CLI, and three examples (Counter, Todo, and a Kanban board written by an agent from the docs alone).
- **Tier 1:** tooling (MCP server, warnings, `keel spec`, an eval harness comparing agents with no tools, the CLI and MCP, a dev server), then theming (custom themes, contrast checks, reactive style props), then language growth that is gated by evidence.
- **Tier 2 (design only):** user-defined components, an `extern` boundary, stores, routing, a standard library.

The language is deliberately small and grows only on evidence, through a [growth policy](docs/growth-policy.md) and a [pressure log](docs/pressure-log.md).

## Implementation

Phase 1 is Go (standard library only), Phase 2 a Rust port of the compiler. The Go design mirrors Rust patterns: an arena of generic nodes, sealed tagged unions, and side tables. The schema table is pure data and exports as JSON, which becomes the interchange contract for the port.

## Documentation

Start at [`docs/README.md`](docs/README.md). Highlights:

- [Vision](docs/vision.md) and [scope](docs/scope.md)
- [Language rules](docs/language/rules.md), [expressions](docs/language/expressions.md), [catalogue](docs/language/catalogue.md)
- [Styles and themes](docs/language/styles-and-themes.md), [diagnostics](docs/language/diagnostics.md)
- [Compiler architecture](docs/compiler/architecture.md), [schema table](docs/compiler/schema-table.md), [runtime](docs/compiler/runtime.md)
- [Agent interface](docs/agent-interface.md) and [eval harness](docs/eval-harness.md)
- [Roadmap](docs/roadmap.md), [decisions](docs/decisions.md), [open questions](docs/open-questions.md)

## Working on Keel (humans and agents)

[`AGENTS.md`](AGENTS.md) is the entry point for any coding agent: the language rules, workflow, conventions and the version control rule. The repo uses [jj](https://github.com/jj-vcs/jj); do not commit or push without asking the maintainer.
