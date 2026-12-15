# Runtime
> Authority: spec    Tier: 0    Status: draft

The compiler knows all dependency edges statically, so there is no dynamic dependency tracking.
- `state` -> signal `{v, subs[]}`. Values immutable; `push/remove/toggle` produce new arrays/records; change by identity.
- `derived` -> computed, recomputed in topological order from the checker's DAG.
- Writes batched per handler, flushed once at the end. Inside a handler, reads see pending writes; `derived` read inside a handler is recomputed on demand (dirty flag). Subscribers run only at the flush.
- Plain bindings: direct subscription, e.g. `s_count.sub(() => t3.textContent = ...)`. No VDOM.
- `If`: anchor comment + mount/unmount of a template clone.
- `For`: keyed reconciler (~60 lines), the only real runtime logic. Each row has a scope with an item signal; rows matched by key; moved on position change; item signal updated on identity change; row bindings subscribe to the item signal. `:bind (field t done)` compiles to an immutable list update of one item.
- Granularity is per state variable, not per field: toggling one todo replaces `todos`, so `visible`/`remaining` recompute and the reconciler walks all keys; rows themselves are not rebuilt. Do not promise per-field granularity.
- Events: one delegated listener per event type on the root (`click input change submit`); elements carry `data-h="<handlerId>"`; row scope via `WeakMap<Element, Scope>`.
- `:bind` on inputs: write `el.value` only if it differs (cursor stability); skip while IME composition is active.
- Output: `index.html`, `app.css`, `app.js` (runtime inlined, target <2KB min in Tier 0; relaxed to <3KB when Tier 1 adds `bindClass` for reactive style props). Templates are `<template>` elements cloned at mount. HTML carries `data-node-id` / path attributes.
