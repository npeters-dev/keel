# Baseline experiment (run 3): the Keel arm

The question: does Keel help an agent, compared with plain HTML, CSS and JavaScript? The design is the six eval tasks in two modes (`keel` and `web`), two fresh agents per cell, the same behavior scripts for both, judged in a real DOM (jsdom) for plain pages and in the fake DOM for generated ones. Date: 2026-12-15.

**Status: this report is the Keel arm by this repository's own subagents; the same-model comparison is in [run-4.md](run-4.md).** At the time of writing only the Keel arm existed. The provider blocked all six plain-web subagent prompts (and a retry of one) with a "reasoning_extraction" message before the agents did anything; the Keel prompts, with the same report questions, were not blocked. I did not try to reword the web prompts around the block. The twelve web trials are prepared and are to be run by another agent or tool (see the handoff sheet in the baseline directory and [README.md](README.md)); until then there is no comparison, and this report is not one.

## The Keel arm
Twelve trials, every one verified by `eval/verify.sh` and not by the agent: **12 of 12 pass.** The current tool was used (text output, `fix`, one-run checking).

| task | commands run (failed), trial 1 / 2 | lines of Keel | how |
|---|---|---|---|
| counter-from-scratch | 4 (0) / 5 (0) | 11 / 11 | one `write` |
| todo-clear-done | 5 (1) / 8 (0) | 39 / 39 | `insert` x2 |
| fix-errors | 5 (1) / 6 (1) | 36 / 36 | one `keel fix` (both) |
| rename-state | 15 (3) / 10 (1) | 37 / 37 | `sed` or `perl`, then `fmt -w` |
| done-counter | 7 (0) / 9 (1) | 38 / 38 | `insert` x2 |
| kanban | 6 (0) / 5 (0) | 107 / 107 | one `write` |

- **The agents converged.** Within a task both agents wrote the same number of lines; for `fix-errors` both files are byte-identical to `examples/todo.keel`, and the two Kanbans differ by 50 bytes. One model and two trials, so this is an observation about low variance, not a result.
- **Both `fix-errors` agents ran `keel fix` straight away** and finished in a handful of commands, where the first eval run needed a manual `sed` session.
- **No agent ran the page.** All twelve stopped at `check` and `build`.

## What the reports found
Counted in the [pressure log](../docs/pressure-log.md) (section "Baseline experiment, Keel arm"): the repeated expression is now mentioned by 7 of 12 reports across four tasks (the strongest language evidence so far); rows cannot be written through an action parameter and constants have to be state (the Kanban only); the output of a mutation lacks an explicit "ok" and carries an outline nobody asked for (6 of 12); nobody can try a page's behavior; `fmt --check` shows no diff; and `any` and `all` were wanted. Fixed on the way: `fmt -w` without a file, and the error for a relative `before:`/`after:` path.

## Limits
- **The kit leaked.** The agent of rename-state trial 2 read `docs/pressure-log.md`, which describes its task. The kit has been fixed for later runs, but these twelve used the old one.
- One model family wrote the compiler and ran the agents; two trials per cell; the self-reports are self-reports.
- No plain-web result: no claim about Keel against HTML, CSS and JavaScript can be made from this report. What can be said is that the tool works for agents that have only its docs, on small tasks, and that their remaining complaints are about repetition and output, not about the language being unlearnable.
- For scale only: the hand-written Todo that serves as the web start state (written by an agent from a behavior spec) is 202 lines in three files for the behavior that is 34 lines of Keel, and nobody has compared how long it takes or how often agents get it wrong.
