# Agent interface (CLI, MCP and HTTP)
> Authority: spec    Tier: mixed    Status: draft

Every interface is a thin adapter over the same engine operations (see [compiler/architecture.md](compiler/architecture.md)). The CLI is Tier 0; MCP, `touched` and the dev server's HTTP API are Tier 1.

- **CLI:** `keel <op> ...` (see "Command line" below). `--format text|json` (default `text`; `call` defaults to `json`, since it takes JSON in). Exit codes: 0 ok, 1 the file has errors (diagnostics printed), 2 op error or usage.
- **MCP (Tier 1):** `keel mcp --root DIR`, tools generated from the op registry.
- **HTTP (Tier 1):** `keel dev` serves `/api/<op>`.

## Envelope

Request fields shared by file ops:
- `file`: path relative to the project root. Optional if the project has exactly one `*.keel` file containing an `App`. Only `.keel` files are accepted.
- `ifHash`: mutating ops only. The `sourceHash` the caller last saw; if the file on disk differs the op fails with `K0001`.
- `format`: `json` or `text`. Adapter option, not part of the op input.

Response fields shared by all ops:
```json
{ "ok": true, "sourceHash": "...", "diagnostics": [ ... ] }
```
`diagnostics` is always an array. `skipped` (only when set) says which checking did not happen because of errors: `["types"]` after parse errors (the type pass did not run) and `["types-partial"]` after structure errors (it checked everything free of them and skipped the declarations, expressions and UI nodes that contain one). More errors can appear in the skipped parts once the errors are fixed. `sourceHash` is the hash of the file on disk when the op ran (the first 16 hex digits of its SHA-256); it is absent for ops without a file. Mutating ops add `applied`, `newHash`, an `outline` slice around the edit and, from Tier 1, `touched`.

- `ok`: the op ran and the file is free of errors afterwards (with `strict`, also free of warnings).
- `applied`: the file on disk changed.
- A mutation that would leave errors is a normal result (`ok: false`, `applied: false`, the diagnostics returned, nothing written), not an op error.

## Operations

Every input is decoded strictly: an unknown field or a wrong type is `K0004`, and the error lists the legal fields. Input and output JSON Schemas are in the registry (`engine.Ops()`).

| Op | Input | Output (besides the envelope) | Mutates |
|---|---|---|---|
| `check` | `file` | `counts {error, warning}` (`strict` arrives with warnings in Tier 1) | no |
| `outline` | `file`, `path?`, `depth?` (default 3), `limit?` (default 200) | `entries [{path, kind, id?, type?, summary}]`, `truncated` | no |
| `inspect` | `file`, `path` | `path`, `kind`, `id?`, `props` (each as written), `missing` (the kind's own props that are not set, with type and whether required), `type?`, `deps?`, `children` (paths), `span`, `source` | no |
| `patch` | `file`, `path`, `form`, `dryRun?`, `ifHash?` | `applied`, `newHash`, `outline`, `source?` (dry run), `diagnosticsOf`, `touched` (Tier 1) | yes |
| `insert` | `file`, `parent` (path; `""` is the file level), `position?` (`first`, `last` (default), `before:<path>`, `after:<path>`; the path is absolute like every path and must name a child of the parent), `form`, `dryRun?`, `ifHash?` | same | yes |
| `remove` | `file`, `path`, `dryRun?`, `ifHash?` | same | yes |
| `move` | `file`, `path`, `to` (parent path), `position?`, `dryRun?`, `ifHash?` | same | yes |
| `write` | `file` (required), `source`, `dryRun?`, `ifHash?` (required if the file exists, unless `overwrite: true`), `overwrite?` | same | yes |
| `fix` | `file`, `codes?`, `path?`, `dryRun?`, `ifHash?` | same as a mutation, plus `fixes [{round, code, path, message}]`; `source` when errors remain | yes |
| `fmt` | `file` or `source` | `file` (the file that was formatted), `source` (canonical), `changed` | no |
| `render` | `file`, `path?` | `path`, `html`: the generated HTML of the node's element (default: the whole `index.html`), not evaluated | no |
| `build` | `file`, `outDir?` (default `dist`) | `files [{path, bytes}]` | writes outputs only |
| `schema` | `kind?` or `diagnostics?` | `schema` (all kinds, or one kind with its example), which for the whole schema includes a `tokens` member (the keys of the default theme per category: `space`, `color`, ...), or `catalogue` (the diagnostic codes) | no |
| `explain` (Tier 1) | `code` | `{code, meaning, causes[], fixExample}` | no |
| `spec` (Tier 1) | none | `{text}`: the compact language spec | no |

Notes:
- `outline` lists List nodes reached through children (not props), starting at `path` (default: the whole file); `depth` counts levels with the start node as level 1. `summary` is the node's own props as written, abbreviated. `type` is the declared type of a state or the inferred type of an expression or derived value.
- `patch` replaces the node at `path` with the form. If `path` names a prop that is not set (`App/VStack[0]/Button[1]/:disabled`), the prop is added, so one op covers both changing and adding props. `remove` also removes a prop. `move` moves children and roots, never props. `insert` adds children.
- `fix` applies the `fix.edits` of the file's diagnostics (a rename to the closest name, `(sym x)` for a bare enum variant, a missing `)`), in rounds: fixing one error can reveal the next, for example a syntax error hides the type pass. Within a round, fixes whose edits overlap wait for the next round, and a round that changes nothing ends it (at most 8). `codes` and `path` limit which diagnostics are fixed. The result lists every applied fix, because "rename to the closest name" is a heuristic. The mutation rules apply to the outcome: the fixed file is printed canonically, checked from scratch and written only if no error remains. If errors remain nothing is written and `source` carries the partly fixed file to continue from; with `dryRun` it carries the would-be file.
- `render` finds the element by its `data-k` path. A node without an element of its own (If and For are comment anchors) is `K0004` and the error lists the paths of elements below it; render one of those.
- `build` writes nothing if the file has errors (the diagnostics are returned with an empty `files`). An output directory is confined to the project root, except for the command line, where a human chose it.
- `schema` kinds come from the schema table and `tokens` from the theme in scope (today only the embedded default; the keys of a custom theme arrive with Tier 1 themes).
- `styles` and `a11y` sections of `inspect` are Tier 1.

## Mutation semantics
Shared by `patch`, `insert`, `remove`, `move`, `write` and `fix` (which works on the text, see below):
1. Load the file; if `ifHash` is given and differs from the hash on disk, fail with `K0001` (the error carries the current hash). Ops that write are serialized within one process.
2. Resolve the target path; if no node exists, fail with `K0005` (the error lists the nearest existing ancestor and the addresses of its props and children).
3. Parse `form` with the normal parser. It must be exactly one node (`K0004` otherwise); for `write`, the whole source is parsed. If the form or source has parse errors, they are returned (`diagnosticsOf: "input"`) and nothing is written. If the file on disk has parse errors it cannot be edited: its diagnostics are returned (`diagnosticsOf: "disk"`). A prop after a child (E0008) is not a parse error for this purpose, because printing fixes it.
4. Apply the edit to a copy of the tree.
5. Print the whole file canonically. A mutation therefore also formats the file, and diffs stay deterministic.
6. Re-parse the printed text and run every pass on it. The new source's diagnostics are the result (`diagnosticsOf: "result"`); the edited in-memory tree is not trusted. Errors the file had before do not matter by themselves: only the new source counts, so a patch that fixes the file is applied.
7. If any error remains, return it and write nothing (`ok: false`, `applied: false`).
8. With `dryRun`, return the would-be hash, outline and source and write nothing.
9. If the printed text equals the file, nothing is written (`applied: false`, `ok: true`). Otherwise write atomically (a temp file in the same directory, `fsync`, then rename; the file mode is kept) and return `newHash`.

`diagnostics` of a rejected mutation describe the file as it would be, not the file on disk: use their `path`, not their line and column. `outline` shows the edited node (or the node that holds an edited prop or atom) and its children; after a removal it shows the parent.

`touched` (Tier 1) lists `{old, new}` for every node whose path changed because of the edit, plus the edit root (`new: null` for a removal). It is capped at 100 entries with a `touchedTruncated` count.

## Op errors
Failures of the operation itself are not diagnostics. They are returned as `{ "error": { "code", "message", "detail" } }` (MCP sets `isError: true`).

| Code | Meaning |
|---|---|
| K0001 | Stale source: `ifHash` does not match the file on disk |
| K0002 | Path outside the project root |
| K0003 | File not found |
| K0004 | Invalid input (unknown field, missing required field, bad enum) |
| K0005 | No node at the given path |
| K0006 | Unknown op (the error lists the ops) |
| K0007 | Code generation cannot compile the program (the error lists the nodes); no checked Tier 0 program triggers it today |
| K0008 | Reading or writing a file failed |

`K0004` also covers a write to an existing file without `ifHash` or `overwrite` (the detail carries the current hash), an invalid position, a move into itself, and a form that is not exactly one node.

## Text format
Every result has a compact text form that is cheaper in tokens than JSON. Diagnostics:
```
E0102 error App/VStack[0]/Button[0] 14:7  unknown prop :onclick
  found: :onclick
  legal: :id :label :disabled :on-click ...
  fix: did you mean :on-click?
```
Outlines are one line per node (`path  : type  summary`), `inspect` lists the props, the state it reads, the props that are not set and the source, a mutation starts with `applied`, `rejected, nothing written`, `dry run, would apply` or `no change`, followed by the outline and the diagnostics, and an op error is the code, the message and a `detail:` JSON line. `engine.Result.Text()` produces all of them, so the command line, MCP and the dev server print the same text.

## Command line
```
keel <command> [flags] [args]          flags may come before, between or after the arguments
  check [file]                         outline [file] [--path P] [--depth N] [--limit N]
  inspect [file] <path>                render [file] [--path P]
  patch [file] <path> <form|->         insert [file] <parent> <form|-> [--position P]
  remove [file] <path>                 move [file] <path> <to> [--position P]
  write <file>   (source on stdin)     fmt [-w | --check] [file|-]
  fix [file] [--code C]... [--path P]
  build [-o dir] [file]                schema [--kind K | --diagnostics]
  call <op> [json|-]                   help [command]
flags of every command: --root DIR (default .), --format text|json, --trace FILE;
flags of mutating commands: --dry-run, --if-hash H (write also --overwrite)
```
- One command per op, plus `call <op> [json]`, which runs any op with its JSON input exactly as MCP will, and `help`.
- The file may be left out, as in the ops, when the project has exactly one `.keel` file with an `App` (`write` always names its file). `keel help <command>` and `keel <command> --help` list a command's flags.
- Paths are relative to `--root`; a file outside it is `K0002` and the message says to use `--root`. `build -o` may write anywhere.
- `fmt` prints the canonical source (the default format is text). `fmt --check` prints nothing and exits 1 if the file is not canonical.
- A form of `-` is read from stdin; `write` always reads its source from stdin; `fmt -` formats stdin.
- `fmt -w` is the `fmt` op followed by a `write` with the hash it read, so it applies the mutation rules: it refuses a file that has errors (the diagnostics are printed). The ops themselves never write in `fmt`.
- `keel parse` is gone: `outline` with a large `--depth` shows the tree.

## Path addressing
Every node has a textual address, computed by `internal/path` (`path.Of`) and resolved back by `path.Resolve`.

```
path    := segment ("/" segment)*
segment := "#" id          a node with :id
         | head ":" name   a declaration with :name (state, derived, action, type, theme)
         | Head            a file-level node: App or keel
         | Kind "[" i "]"  a UI child: the i-th UI child of its parent (all UI kinds counted together)
         | head "[" j "]"  any other child: the j-th child with that head
         | "$" k           an atom child: the k-th child overall
         | ":" key         a prop value
```
- Examples (all resolve in `examples/todo.keel`): `App/VStack[0]/HStack[1]/Button[1]`, `App/VStack[0]/If[4]/then[0]/Text[0]`, `App/VStack[0]/HStack[1]/Button[1]/:on-click`, `derived:visible/match[0]/case[1]`.
- A node with `:id` is addressed as `#id` in place of its `Kind[i]` (`App/#form/Button[0]`). Prefer `:id` anchors for nodes edited repeatedly, since indexed segments shift when siblings are inserted or removed.
- Named declarations are absolute: `state:todos` is the address of that state wherever it sits, and descendants continue from it (`state:todos/:type`).
- A prop segment addresses the value node itself: `Button[1]/:on-click` is the `(set ...)` node, and its children are `$0`, `$1` or `set[0]`.
- `Resolve` also accepts a leading `#id` as a global shorthand (`#form/Button[0]`). Duplicate ids or names (E0109, E0110) make addresses ambiguous; the first match wins.
- When nothing is found, `Resolve` returns the longest prefix that resolved and the addresses of that node's props and children, which becomes the `K0005` detail.
- Mutating tools return the updated outline slice (Tier 0) and `touched: [{old, new}]` (Tier 1), since indexed paths shift on insert/remove.

## Op trace
`KEEL_TRACE=<file>` (or `--trace`) appends one JSON line per completed op, from every interface:
```json
{"ts":"...","op":"patch","file":"app.keel","ok":false,"applied":false,"codes":["E0102"],"hashBefore":"...","hashAfter":"...","ms":3,"errorCode":null}
```
It never logs source text. The [eval harness](eval-harness.md) reads it to measure turns, diagnostics seen and rejected mutations.

## MCP server (Tier 1)
- Transport: stdio, newline-delimited JSON-RPC. The protocol channel is stdout; logs go to stderr. The server is implemented without dependencies.
- Protocol revision: pinned at implementation time against the current MCP specification and recorded here. _Not yet pinned._
- **Tools:** one per registry op, named `keel_<op>`; the description is the op's doc and the input schema is the op's JSON Schema. A failed check is a normal result; `isError` is set only for op errors (`K` codes).
- **Instructions:** the initialize result carries a short guide to the working loop: read `keel_spec` or `keel://spec` once; write with `keel_write` or `keel_patch`; read diagnostics and use `legal` and `fix`; `keel_inspect` before editing; use `:id` anchors; pass `ifHash`.
- **Resources:** `keel://spec`, `keel://schema` and `keel://schema/<kind>`, `keel://diagnostic/<code>`, `keel://examples` and `keel://examples/<name>`.
- **Safety:** every file argument is confined to `--root`, exactly as in the CLI.

## Dev server API (Tier 1)
- `keel dev` binds loopback only (default `127.0.0.1:8787`); `--token` optionally protects the API.
- `POST /api/<op>` takes the op input as JSON and returns the same envelope; op errors map to HTTP 4xx with the JSON error body.
- It serves the last successful build from memory. Live reload uses server-sent events at `/__keel/events`; on a failed build the page shows an overlay with the diagnostics text over the last good build.
- There is no runtime-error beacon in Tier 1: verification stays static.
