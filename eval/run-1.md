# Mini eval, run 1

Five tasks, one trial each, one agent per trial: a fresh `general` subagent of the same model family that wrote the compiler, given only `prompt.md` (a private copy of `docs/`, the `keel` command line, and `examples/counter.keel` except for the first task). Date: 2026-12-15. How to repeat it: [README.md](README.md).

## Results
Every result was verified by `eval/verify.sh` (not by the agent's word): `keel check`, `keel build`, and a behavior script in the fake DOM.

| Task | Result | Ops in the trace | How the agent edited |
|---|---|---|---|
| `counter-from-scratch` | pass | `write`, `check`, `build` | one `write` from stdin |
| `todo-clear-done` | pass | `insert`, `check`, `build` | one `insert` |
| `fix-errors` | pass | `check` x3, `build`; one call failed before reaching an op (`check` without a file) | `sed` (4 edits outside `keel`) |
| `rename-state` | pass | `check` x2, `fmt` x2, `write`, `build` | `sed`, then `fmt -w` |
| `done-counter` | pass | `outline`, `insert` x2, `check`, `build` | two `insert`s |

3 to 6 ops per task, no rejected mutation, no op error in any trace. No agent used `patch`, `remove` or `move`. No agent had trouble with the language itself: the forms, `where`, `fmt`, `derived` and `set` were all written correctly the first time, from the docs.

## What this does and does not show
- It shows that the docs plus the CLI are enough for an agent that has never seen Keel to write and change small programs correctly, and that the diagnostics were enough to fix a file with four errors in two stages (one extra round, because the type errors only appear after the structure errors are fixed).
- It does **not** test the thesis. The tasks are small, the language was never the obstacle, and the mutation ops (the part that is supposed to make edits safer than text editing) were barely used: two agents edited with `sed`, three used `write` or `insert` on a clean file. Nothing here shows that Keel is more reliable than HTML, CSS and JS; that needs the Tier 1 harness (same tasks with no tools, the CLI and MCP, and a plain web baseline).
- Limits: one trial per task, so no estimate of noise; a single model that is the same family as the builder; the agents ran inside this repository, so they may have seen its project instructions despite the prompt; `docs/language/rules.md` contains the full Todo, so `fix-errors` could in principle be solved by copying; the confusion and wishes are self-reports.

## Findings
Logged in [../docs/pressure-log.md](../docs/pressure-log.md) with counts. Fixed in the same change as the eval because they were plain mismatches or cheap clarifications:
- The CLI required the file argument although the docs said it was optional; now optional.
- `keel insert --help` listed flags in Go's `-flag` style, not the ones the main help used, and printed the `KEEL_TRACE` path of the harness as a default; now every command has `keel help <command>` in one style without environment defaults.
- E0202 for a bare enum variant (`active` instead of `(sym active)`) now says so and carries the machine-applicable fix.
- A check that stopped before the type pass now says so (`skipped: ["types"]`).
- Docs: an example of filtering a list in place with `set` and `where`; a quick start in the README.

Left open on purpose (one occurrence each, or a design decision): a `rename` op, applying diagnostic fixes, showing the resulting text of a mutation, the default output format, accepting mutations that fix some but not all errors.

## Something found before the eval, not by an agent
While checking the `fix-errors` verifier with the mutation ops I could not repair the file one error at a time: every patch was rejected because the file still had other errors, and the type errors do not even appear until the structure errors are gone. The agent avoided this by editing with `sed`. See the pressure log.
