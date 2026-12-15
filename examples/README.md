# Examples

- `counter.keel`: the smallest app (state, text binding, a handler).
- `todo.keel`: the PoC milestone (derived state, actions, `For`, `If`, `match`, write-through `:bind`).

These files are golden-test inputs and are kept in canonical form: a test fails if `keel fmt` would change them. After editing one, run `go run ./cmd/keel fmt -w examples/<name>.keel` and review the diff.
