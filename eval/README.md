# Mini eval (Tier 0 step 8)

A manual eval: a few small tasks, each given to an agent that has never seen Keel, with only the documentation and the `keel` command line. The goal is to find what is hard for an agent, not to produce a score. Findings go to [../docs/pressure-log.md](../docs/pressure-log.md); the design of the full, automated harness (Tier 1) is in [../docs/eval-harness.md](../docs/eval-harness.md).

## Tasks
| Task | Start | What it tests |
|---|---|---|
| `counter-from-scratch` | nothing, no example | learning the language from the docs and writing a program |
| `todo-clear-done` | the Todo | adding a feature: `where`, `set`, a derived-looking `:disabled`, finding the right place |
| `fix-errors` | the Todo with 4 injected errors in two stages | reading diagnostics and fixing a file that has several errors |
| `rename-state` | the Todo | a rename across the file (there is no rename op) |
| `done-counter` | the Todo | adding a `derived` value and showing it |
| `kanban` | nothing, no example | a larger program from a spec of observable behavior (about a dozen behaviors); the result is `examples/kanban.keel` |

Each task is `tasks/<id>/task.md` (the prompt), `start.keel` (optional), `no-examples` (optional: no example file for the agent) and `verify.js` (checks behavior in the fake DOM by what is on the page, not how the app is written).

## Running a trial
```
eval/setup.sh <task> <run-dir>      # workspace, a copy of the docs, a keel wrapper, prompt.md
# give <run-dir>/prompt.md to an agent; it works in <run-dir>/ws using <run-dir>/bin/keel
eval/verify.sh <task> <run-dir>     # keel check, build, behavior under Node, trace summary
```
The wrapper sets `KEEL_TRACE` and logs every call (including ones that fail before reaching an op) to `commands.log`. `summarize-trace.js` reports ops by name, diagnostic codes, rejected mutations, op errors, ops until the first clean result, edits made outside `keel` (a break in the hash chain) and dry runs. Use a fresh agent session for each trial; the agent should not know the language beforehand.

Results: [run-1.md](run-1.md) (five small tasks), [run-2.md](run-2.md) (the Kanban board).

## Limits
- One trial per task and one agent; there is no noise estimate. Read the results as observations.
- The agent's own report (confusion, wishes) is as important as the pass/fail result.
- The docs the agent reads are a copy of `docs/`, which contains the full Todo in `language/rules.md`.
- Agents that run inside this repository may see its project instructions; the prompt tells them to use only the kit.
