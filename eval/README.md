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

Results: [run-1.md](run-1.md) (five small tasks), [run-2.md](run-2.md) (the Kanban board), [run-3.md](run-3.md) (the baseline experiment: the Keel arm), [run-4.md](run-4.md) (Keel against plain web, same model).

## Limits
- One trial per task and one agent; there is no noise estimate. Read the results as observations.
- The agent's own report (confusion, wishes) is as important as the pass/fail result.
- The docs the agent reads are a copy of `docs/`, which contains the full Todo in `language/rules.md`.
- Agents that run inside this repository may see its project instructions; the prompt tells them to use only the kit.

## Plain-web mode (the baseline)
`eval/setup.sh <task> <run-dir> web` prepares the same task for an agent that writes plain HTML, CSS and JavaScript: no Keel, no docs, only `node` and `bin/web smoke` (load the page in a DOM and print script errors and the page's text). `eval/verify.sh <task> <run-dir> web` runs the task's behavior script against the workspace.

- **A real DOM.** Hand-written pages need one, so `KEEL_MODE=web` runs the behavior scripts in jsdom (`lib/jsdom-page.js`, a dev dependency of `eval/` only: `cd eval && npm install`). It has the same interface as the fake DOM and behaves like a browser where the scripts can tell (a disabled button does not fire, a checkbox click toggles it, Enter submits a form). The adapter was checked by running every behavior script on the Keel pages agents wrote in both DOMs (all pass in both) and by breaking the Kanban in nine ways (both DOMs fail them all).
- **Start states.** `web-start/todo` is a hand-written Todo written by an agent from a behavior spec (202 lines in three files, against 34 lines of Keel for the same behavior); `web-start/todo-broken` has four injected errors that mirror the Keel `fix-errors` task (a typo that stops the script, a wrong event name, a wrong value, a wrong field), each one individually necessary to break the behavior check.
- **The adapter is tested.** `node eval/test-adapter.js` checks it (deferred scripts, DOMContentLoaded, disabled controls, checkbox, Enter in a form); a defect in it once failed a correct page. The Kanban script has a strict reading (the exact heading text the task asks for) and a lenient one (`KEEL_LENIENT=1`, ignoring the punctuation of the headings), which `verify.sh` prints when the strict one fails.
- **Same scripts, same labels.** The web prompts say that a control "labelled exactly" X means its visible text or `aria-label`.
