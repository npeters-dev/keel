# Compiler architecture
> Authority: spec    Tier: mixed    Status: draft

## Pipeline

1. **Parse** (`internal/syntax`): text to a generic arena tree. Schema-agnostic; enforces grammar rules only.
2. **Structure pass** (`internal/check`): conformance to the schema table (heads, props, slots, file shape). E01xx.
3. **Type pass** (`internal/check`): runs on every tree that has no parse errors. Where the structure pass found errors it skips the declarations, expressions and UI nodes that contain them (and everything below a node it rejected without looking inside), keeps their names with the type `invalid`, and checks the rest; `Typed.Partial` says so. Resolves declarations (types, state, derived with cycle detection, actions), infers and checks every expression with expected types and type variables driven by the schema table, validates style tokens against the theme scale and writes against the writable-path rules, and produces the `check.Typed` side tables (see [../language/expressions.md](../language/expressions.md)). E02xx-E04xx. The pass reads the theme through a small `check.Scale` interface that `*theme.Theme` satisfies, so `check` does not import `theme`.
4. **Codegen** (`internal/gen`): HTML, atomic CSS and JS from the typed tree. See [runtime.md](runtime.md).

The pipeline is pure: it takes source text and embedded data and returns trees, side tables and diagnostics. All file access, caching, JSON envelopes and interfaces live in the engine layer below.

## Layering and dependency rule

```
syntax  ir  schema  path  theme  check  gen  format  diag     pure compile pipeline
    ^
engine                                                    Project, op registry, envelope, trace, atomic writes
    ^
cli     mcp     dev     (cmd/keel)     eval (cmd/keel-eval)
```

Rules, enforced by an import-direction test (`internal/archtest`):
- Pipeline packages never import `engine`, `cli`, `mcp` or `dev`.
- `cli`, `mcp`, `dev` and `eval` import `engine` (and `diag` types) only, never `check`, `gen` or `syntax` directly.
- `schema` and `ir` import nothing from the pipeline.
- No package imports `cmd/*`.

## Engine

The engine is the one place that touches the file system and shapes responses for agents.
- A **Project** is a root directory (all paths are confined under it). Loading a file reads it, hashes it, parses and checks it; results are memoized by content hash.
- **Operations are data**, like the schema table: an op registry lists name, doc, whether it mutates, hand-written JSON Schemas for input and output, and the handler. One registry entry yields the CLI subcommand, the MCP tool and the HTTP endpoint, so the interfaces cannot drift apart. Adding an op is one entry. Schemas are hand-written, never derived by reflection.
- Every response uses a common envelope with a `sourceHash`; mutating ops accept `ifHash` for optimistic concurrency, write atomically (temp file and rename), and never write a file that would contain errors.
- Ops can be traced to a JSONL file for evals and debugging (`KEEL_TRACE`).
- `Project.Call(op, json)` is the one entry point: it looks the op up, decodes the input strictly, serializes ops that write, runs the op and traces it. An op returns an `engine.Result` (an envelope with a JSON form and a compact `Text()` form) or an `*engine.Error`.
- Mutations edit a clone of the tree (`treeedit.go`), print it canonically, analyze the printed text from scratch and write only if it is free of errors; see `mutate.go`.
- Tests: golden transcripts of every op (JSON and text, `testdata/engine`), schema validation of real inputs and outputs, a fuzz target that asserts applied mutations leave a clean, canonical file, and a fault test for the atomic write. A mutation check (breaking the code in specific ways and requiring the tests to fail) was run by hand for the guarantees that matter: confinement, `ifHash`, rejecting errors, serialization.
- The envelope, op table, error codes and mutation semantics are specified in [../agent-interface.md](../agent-interface.md).

## Compiler IR (internal)

```go
type NodeID int32      // 0 is the invalid sentinel
type NodeKind uint8    // List, Int, Str, Bool, Ident, Keyword
type Span struct{ Start, End int }   // byte offsets into the Source
type Prop struct{ Key string; KeySpan Span; Value NodeID }

type Node struct {
  ID       NodeID
  Parent   NodeID
  Kind     NodeKind
  Span     Span
  Head     string     // List only
  Text     string     // Str value, Ident name, Keyword name (no colon)
  Int      int64
  Bool     bool
  Props    []Prop     // List only, source order
  Children []NodeID   // List only
}

type Tree struct { Src *Source; Nodes []Node; Roots []NodeID }
```
- Node classes (derived from the schema table, not stored in the node): UI (VStack...), Expr (+, fmt, if...), Decl (state, derived, action, type, theme; Tier 2: component, extern), Type (List, Record, Enum, Int...).
- Atoms are nodes too (Int, Str, Bool, Ident, Keyword), so the tree is fully uniform.
- "TypedAST" = AST + side tables indexed by NodeID: `Types`, `Deps`, `Resolved`. The checker does not mutate the tree.
- `Deps: map[NodeID][]StateRef` drives both `inspect` and codegen.
- Nodes are generic: there are no per-kind Go structs and no per-kind `Props` union. Typed access (which props exist, their types, which children are allowed) comes from the schema table's `KindDef`. This keeps "adding a form = one table entry" true. See [decisions.md](../decisions.md).
- Rust mapping stays 1:1: `Vec<Node>` with `u32` ids, enums for `PropType` and `TypeSpec`, side-table Vecs.

## Dispatch rule

The checker, formatter and codegen dispatch on the schema entry for each Kind (a registry), not on a growing `switch` over node types. Adding a form should be one table entry plus its codegen and tests. This also ports cleanly to Rust.

## Package layout
What exists today; entries marked Tier 1 are not built.

```
cmd/keel/            main: calls internal/cli
internal/diag/       Diagnostic type and the code catalogue
internal/syntax/     tokens, lexer, parser (schema-agnostic)
internal/ir/         Tree, Node, NodeID, Span, Source
internal/format/     canonical printer
internal/path/       node addresses: path.Of and path.Resolve
internal/schema/     table data, registry, JSON export, self-validation
internal/check/      structure pass, type/ref pass, hook registry
internal/theme/      default.keel (embedded), loader, Scale interface
internal/gen/        emitters
internal/runtime/    embedded JS runtime
internal/engine/     Project, op registry, envelope, mutations, op trace, atomic writes, text forms (Result.Text)
internal/archtest/   import-direction test
internal/doctest/    tests that run the docs' keel blocks and compare the catalogue with the schema table
internal/testutil/   golden-file helpers shared by tests
internal/cli/        thin adapters: args -> engine op -> json/text
internal/mcp/        (Tier 1) MCP server: tools from the op registry, resources
internal/dev/        (Tier 1) dev server: build cache, live reload, /api/<op>
internal/spec/       (Tier 1) spec generation from the schema table
cmd/keel-eval/       (Tier 1) eval runner; eval/ holds tasks
```

The schema table is described in [schema-table.md](schema-table.md).
