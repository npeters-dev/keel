# Runtime
> Authority: spec    Tier: 0    Status: draft

The runtime is `internal/runtime/runtime.js`, embedded verbatim into every page; how the compiler uses it is in [codegen.md](codegen.md). There is no dependency tracking at run time: the compiler knows every dependency edge statically and emits it.

## State and updates
- `state` is a signal `{v, subs, deps}`. Values are immutable: `push`, `remove`, `toggle` and `set` through fields produce new arrays and records, and a change is detected by identity (`Object.is`).
- `derived` is a computed with a dirty flag. Writing a state marks the derived values that read it (the `link` edges) dirty and queues the subscribers; a derived value is recomputed when it is read.
- Writes are batched per handler: `batch` runs the handler and then flushes once. Inside the handler reads see pending writes (a write sets `.v` immediately and a derived value read after it is recomputed on demand). Subscribers run only at the flush, each once, in the order they were queued, and a subscriber that queues more work (the reconciler updating a row) is run in the same flush.
- A binding is `bind(deps, fn)`: it subscribes `fn` to the signals it reads and runs it once. There is no virtual DOM; `fn` assigns directly to a node.
- Granularity is per state variable, not per field: toggling one todo replaces `todos`, so `visible` and `remaining` recompute and the reconciler walks all keys. Rows whose item did not change are not touched. Do not promise per-field granularity.

## Scopes
`bind` registers its own cleanup with the current scope (`own`). `scope(fn)` runs `fn` collecting those cleanups and returns a `dispose` function that unsubscribes every binding made inside and removes them from the pending queue. Rows and branches are mounted inside scopes, so a removed row or branch stops updating at once.

## Conditions and lists
- `cond(anchor, deps, pick, branches)` (for `If`) mounts the branch `pick()` selects (or none) before the anchor comment, inside its own scope, and disposes and removes the previous branch when the choice changes.
- `each(anchor, deps, list, keyOf, mk)` (for `For`) keeps one row per key before the anchor comment. Rows are matched by key: an existing row whose item changed gets the new item through its item signal (`put`), so only its bindings rerun; a new key builds a row with `mk(item)`; a key that left is disposed and removed; the remaining rows are moved only when out of place, by walking from the last row backwards. A duplicate key in one list raises an `Error`.
- A row is `{item: signal, el, dispose, f}`; `reg` records it for its root element so that delegated handlers can find it with `rowOf(el, f)` (walking up from the event target, `f` being the id of the `For` it belongs to). Bindings inside a row read `row.item.v` and subscribe to `row.item`.
- In a handler a row variable reads the row from the source list by key (`rowNow`) when the rows can be written back, so reads see earlier writes of the same handler.

## Events
One delegated listener per used event type is attached to the app root: `click`, `input`, `change` and `submit`. Elements carry `data-h-<event>="<handlerId>"` and the handler receives the matched element.
- `submit` is the Enter key (`keydown`), and it is ignored while an IME composition is active.
- `input` ignores events while composing and runs again at `compositionend`, so the state holds the composed text.
- `:bind` on an input writes `el.value` only if it differs from the state (so the cursor does not jump).

## Helpers
`eq` (structural equality), `nextId`, `setIn` (immutable update along a field path), `div` and `mod` (raise `RangeError` on a zero divisor).

## Size
The runtime is about 2.5 KB minified (1.3 KB gzipped), measured with a real minifier. The budget is 3 KB minified, which also leaves room for Tier 1's `bindClass`. A test keeps the source, with comments and indentation removed, under 3800 bytes, which is a stand-in for minifying (the real minified size is about 70% of it).
