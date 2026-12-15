# Examples

- `counter.keel`: the smallest app (state, text binding, a handler).
- `todo.keel`: the PoC milestone (derived state, actions, `For`, `If`, `match`, write-through `:bind`).
- `kanban.keel`: a Kanban board with three columns, a work-in-progress limit, a filter, editable titles and a summary (nested `For`, derived chains, enums everywhere). It was written by an agent that had only the docs and the CLI and is kept exactly as it came, including its repetition; its task and behavior script are `eval/tasks/kanban`, and `testdata/gen/dom/kanban.test.js` runs that script against the compiled page.

These files are golden-test inputs and are kept in canonical form: a test fails if `keel fmt` would change them. After editing one, run `go run ./cmd/keel fmt -w examples/<name>.keel` and review the diff.
