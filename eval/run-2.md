# Mini eval, run 2: the Kanban board

One larger task, one trial: a fresh `general` subagent, given only `prompt.md` (a private copy of `docs/`, the `keel` command line, no example file; `docs/language/rules.md` still contains the Todo). The spec is [tasks/kanban/task.md](tasks/kanban/task.md); the result is shipped unchanged as [../examples/kanban.keel](../examples/kanban.keel). Date: 2026-12-15.

## Result
Passed on the first try: 4 ops (`write`, `check`, `outline`, `build`), no rejected mutation, no error, no edit outside `keel`. The agent wrote the whole program in one `write`. The behavior script (about a dozen behaviors: initial board, adding, moving, creation order within a column, the work-in-progress limit, the limit ignoring the filter, filter and heading counts, priority cycling, in-place title edit, delete, the summary with rounding and an empty board) was written before the trial and never shown to the agent. It was not validated against a reference solution, so after the pass I broke the agent's program in 12 specific ways (limit 4, no zero guard, wrong rounding, filter ignoring priority, a Done card allowed into a full Doing, limit counting only shown cards, summary counting only shown cards, title not trimmed, heading counts ignoring the filter, wrong priority cycle, Todo move ignoring the limit, no `Nothing here`). The script failed on all 12.

## The program
116 lines. Structure the agent chose: five enum and record types; five states (`cards`, a constant `columns` list, `draft`, `filter`, `doing-limit`); six derived values (`shown`, `doing-count`, `done-count`, `total`, `percent-done`, `doing-full`); one action (`add-card`, shared by the button and Enter); a view with an outer `For` over `columns` and an inner `For` over that column's shown cards, so the card markup is written once. Row edits (`:bind (field card title)`, the priority cycle, the moves, delete) go through a `For` over a `where` over a derived value, and write back to `cards` by key.

## Size (the verbosity question)
| | Keel source | atoms | app-specific output (app JS + HTML) | whole page (with runtime and CSS) |
|---|---|---|---|---|
| Todo | 34 lines, 1,532 bytes | ~370 | 4,227 bytes | 11,329 bytes |
| Kanban | 114 lines, 4,898 bytes | ~980 | 8,195 bytes | 15,459 bytes |

The Keel source is 0.6 times the app-specific generated code for the Kanban (0.36 for the Todo); the fixed cost of the runtime and base CSS (about 7 KB) matters less as programs grow. These numbers say Keel is not large compared with its own output. They say nothing about hand-written HTML, CSS and JavaScript, which would need a baseline.

## What the agent could not write well
The language ceilings it reported are in the [pressure log](../docs/pressure-log.md): no way to name an expression used twice, actions that cannot write through a row parameter, no constant data, enums not displayable by `fmt`, no group-by count, no-op arms in `match`, and no way to show which filter is selected. None was blocking: every required behavior was written, and the program reads clearly. Two notes that count in favor of the design: a `For` nested in a `For` worked, and `:bind` and `remove` inside a `For` over a `derived` list wrote back to the right state without the agent knowing how.

## Limits
One trial, one agent of the builder's own model family, who may have seen the repository's project instructions; the spec was written by the language's author and fits what the language can do (`div` by zero, enums and `where` all exist). The page was checked in the fake DOM only; nobody has looked at it in a browser yet.
