# Conventions
> Authority: spec    Tier: 0    Status: draft

## Go
- Standard library only in Tier 0. Ask the user before adding a dependency.
- `gofmt` everything; keep packages small; return errors as values; use table-driven tests.
- Package layout and the dispatch rule: see [compiler/architecture.md](compiler/architecture.md). Checker, formatter and codegen dispatch on the schema entry through registries, never a growing `switch` over node types.
- All outputs (formatter, diagnostics JSON, schema JSON, generated code) are deterministic; golden tests compare bytes.
- Dependency direction is enforced by a test (`internal/archtest`): pipeline packages never import `engine` or adapters; `cli`, `mcp`, `dev` and `eval` import `engine` only. See [compiler/architecture.md](compiler/architecture.md).
- Adding an op = one registry entry in `internal/engine`, hand-written JSON Schemas for its input and output, and golden tests. Never derive schemas by reflection.
- Keep Go shapes portable to Rust (sealed interfaces for tagged unions, no reflection, no nondeterministic map iteration in outputs).

## Golden tests
- Inputs live in `testdata/<area>/*.keel` with expected output in a sibling `.golden` file.
- `KEEL_UPDATE_GOLDEN=1 go test ./...` regenerates goldens (an environment variable, not a flag, so `go test ./...` works in packages without golden tests); review the diff before accepting.
- Write the golden test before the code.

## Tests that run generated code
Generated pages are run under Node in a dependency-free fake DOM (`testdata/gen/dom/minidom.js`); a scenario file per program clicks through the page and asserts it. These tests skip when `node` is not on the PATH. Add a scenario whenever a new form gets code generation, and a mutant for each behavior it must keep (a table in `internal/gen/gen_test.go` breaks the generated code on purpose and requires the scenario to fail). A scenario that no mutant can break is not testing what it claims.

## Docs
- Plain markdown only. No tool-specific frontmatter or commands.
- Every doc starts with `# Title` and a header line: `> Authority: spec | informational | generated    Tier: 0 | 1 | 2 | mixed    Status: draft`.
- Use relative links between docs; avoid "section N" references.
- Fence conventions for Keel source:
  - ```` ```keel ````: a complete, valid program or file. `internal/doctest` parses and checks every such block.
  - ```` ```keel fragment ````: a partial snippet, a snippet containing `...`, or a Tier 2 design sketch. Skipped by the test.
  - Go, JSON and other languages use their own fence labels.
- Docs and code change together. If you change the language, update `docs/` and `examples/` in the same change.
- `language/catalogue.md` is maintained by hand until it is generated (Tier 1, `keel schema --markdown`); `internal/doctest` fails if a kind of the schema table is missing from it or if a kind's row does not name one of its props. Once it is generated, generated files are compared against the committed copy by a test; regenerate with `KEEL_UPDATE_GOLDEN=1 go test ./...` and review the diff.

## How to add a language form
Follow [growth-policy.md](growth-policy.md). Checklist:
1. A pressure-log entry in [pressure-log.md](pressure-log.md) showing the need.
2. A schema table entry (data only), plus hooks if unavoidable (hooks are named, never function values).
3. Diagnostics: new codes are appended, never reused or renumbered.
4. Docs: catalogue, expressions or styles as appropriate; decisions log if it changes a decision.
5. An example using the form in `examples/` or a golden test input.
6. Golden tests: parse/fmt, diagnostics, generated output.
7. Language version: additive within a version, or bump it.

## Version control (jj)
- This repo uses jj. Never commit, push or change bookmarks without asking the user first, even if the change was already approved.
- Prefer small, reviewable working-copy states; describe changes only when the user asks.
