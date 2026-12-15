# Agent interface (CLI, MCP and HTTP)
> Authority: spec    Tier: mixed    Status: draft

Every interface is a thin adapter over the same engine operations (see [compiler/architecture.md](compiler/architecture.md)). The CLI is Tier 0; MCP, `touched` and the dev server's HTTP API are Tier 1.

- **CLI:** `keel <op> ...` with `--format text|json` (default `text` on a terminal, `json` otherwise). Exit codes: 0 ok, 1 diagnostics with errors, 2 op error or usage.
- **MCP (Tier 1):** `keel mcp --root DIR`, tools generated from the op registry.
- **HTTP (Tier 1):** `keel dev` serves `/api/<op>`.

## Envelope

Request fields shared by file ops:
- `file`: path relative to the project root. Optional if the project has exactly one `*.keel` file containing an `App`.
- `ifHash`: mutating ops only. The `sourceHash` the caller last saw; if the file on disk differs the op fails with `K0001`.
- `format`: `json` or `text`. Adapter option, not part of the op input.

Response fields shared by all ops:
```json
{ "ok": true, "sourceHash": "...", "diagnostics": [ ... ] }
```
Mutating ops add `applied`, `newHash`, an `outline` slice around the edit and, from Tier 1, `touched`.

- `ok`: the op ran and the file is free of errors afterwards (with `strict`, also free of warnings).
- `applied`: the file on disk changed.
- A mutation that would leave errors is a normal result (`ok: false`, `applied: false`, the diagnostics returned, nothing written), not an op error.

## Operations

| Op | Input | Output (besides the envelope) | Mutates |
|---|---|---|---|
| `check` | `file`, `strict?` | `counts {error, warning}` | no |
| `outline` | `file`, `path?`, `depth?` (default 3), `limit?` (default 200) | `entries [{path, kind, id?, type?, summary}]`, `truncated` | no |
| `inspect` | `file`, `path` | `{kind, props (resolved), type?, deps?, styles?, a11y?, span, source}` | no |
| `patch` | `file`, `path`, `form`, `dryRun?`, `ifHash?` | `applied`, `newHash`, `outline`, `touched` (Tier 1) | yes |
| `insert` | `file`, parent `path`, `position` (`first`, `last`, `before:<path>`, `after:<path>`), `form`, `dryRun?`, `ifHash?` | same | yes |
| `remove` | `file`, `path`, `dryRun?`, `ifHash?` | same | yes |
| `move` | `file`, `path`, `to` (parent path), `position`, `dryRun?`, `ifHash?` | same | yes |
| `write` | `file`, `source`, `dryRun?`, `ifHash?` (required if the file exists, unless `overwrite: true`) | same | yes |
| `fmt` | `file` or `source` | `source` (canonical) | no |
| `render` | `file`, `path?` | `html` (static fragment with binding annotations, not evaluated) | no |
| `build` | `file`, `outDir` | `files [{path, bytes}]` | writes outputs only |
| `schema` | `kind?` | the schema table as JSON (all kinds or one, with its example), including token keys for the theme in scope | no |
| `explain` (Tier 1) | `code` | `{code, meaning, causes[], fixExample}` | no |
| `spec` (Tier 1) | none | `{text}`: the compact language spec | no |

Non-op commands: `keel mcp`, `keel dev`, `keel help`.

## Mutation semantics
Shared by `patch`, `insert`, `remove`, `move` and `write`:
1. Load the file; if `ifHash` is given and differs from the hash on disk, fail with `K0001` (the error carries the current hash).
2. Resolve the target path; if no node exists, fail with `K0005` (the error lists the nearest existing ancestor and its children's paths).
3. Parse `form` with the normal parser. It must be exactly one node; for `write`, the whole source is parsed.
4. Apply the edit to a copy of the tree.
5. Print the whole file canonically. A mutation therefore also formats the file, and diffs stay deterministic.
6. Re-parse the printed text and run every pass on it. The new source's diagnostics are the result; the edited in-memory tree is not trusted.
7. If any error remains, return it and write nothing.
8. With `dryRun`, return the would-be hash and outline and write nothing.
9. Otherwise write atomically (a temp file in the same directory, then rename) and return `newHash`.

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
| K0006 | Unknown op |

## Text format
Diagnostics, outlines and `inspect` have a compact text form that is cheaper in tokens than JSON:
```
E0102 error App/VStack[0]/Button[0] 14:7  unknown prop :onclick
  legal: :label :disabled :on-click :id :note
  fix: rename to :on-click
```

## Path addressing
- UI nodes: `Kind[i]` (index among UI siblings) or `#id` when the node has `:id`; `outline` shows ids first. Prefer `:id` anchors for nodes edited repeatedly.
- Role segments: `If/then[0]`, `If/else[0]`, `match/case[0]`, `For[0]` (single child).
- Declarations by name: `state:todos`, `derived:visible`, `action:add-todo`, `theme:brand`, `type:Todo`.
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
