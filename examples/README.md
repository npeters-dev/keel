# Examples

- `counter.keel`: the smallest app (state, text binding, a handler).
- `todo.keel`: the PoC milestone (derived state, actions, `For`, `If`, `match`, write-through `:bind`).

These files are also golden-test inputs. Their prop order follows semantic order as written in the design, not the formatter's canonical order (`:id`, the kind's own props, style props, `:note`). Do not reorder them by hand: once `keel fmt` exists, run it to normalize the files, and review the diff once.
