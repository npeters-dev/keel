# Code generation
> Authority: spec    Tier: 0    Status: draft

`internal/gen` compiles a program that passed the checker (`check.Typed`) and a theme into three files. The output is deterministic: the same input gives the same bytes.

| File | Content |
|---|---|
| `index.html` | The document: `<html data-theme="...">`, the title from `App :title`, an empty `<div id="app">`, one `<template>` per view, and the script tag. |
| `app.css` | The theme's custom properties, the base stylesheet for the primitives, then the atomic classes that are used, sorted by class name. |
| `app.js` | The runtime, then state, derived values, actions, handlers and the view wiring, in one function scope. |

`keel build [-o dir] <file>` writes them (default directory `dist`). Diagnostics are printed as for `keel check` and nothing is written if there are errors. A program the checker accepts but the generator cannot compile yet fails with a message listing the unsupported nodes and their paths (see "Not supported yet").

## HTML
- The page is built on the client from templates. A template holds the static markup of one view with no whitespace between nodes, so the script reaches a node by its child-index path (`r0.childNodes[0].childNodes[1]`). Literal text is baked into the template; dynamic values are bound after mounting.
- Every element carries `data-k="<path>"` (see [../agent-interface.md](../agent-interface.md)) for tooling, and `data-h-<event>="<n>"` for each handler.
- The mapping of each kind to elements is declarative in the schema table (`HTMLSpec`): tag, base class, fixed attributes, the prop that is the text content and the props written as boolean attributes. `Heading` and the other kinds that name an `Emit` hook are emitted by registered functions. Text is HTML-escaped.

## CSS
- `:root[data-theme="<name>"]` holds one custom property per theme token (`--space-4`, `--color-primary`).
- The base stylesheet styles the primitives (stacks, buttons with hover, focus-visible and disabled states, inputs, labels, headings) using only those properties.
- A style prop becomes one atomic class per value: `:gap 4` is `.gap-4{gap:var(--space-4)}`, `:bg (sym surface-alt)` is `.bg-surface-alt{background-color:var(--color-surface-alt)}`. Props that take a closed symbol set map to CSS values (`:align (sym end)` is `.al-end{align-items:flex-end}`). A Bool prop with a class adds it when true (`:wrap true` is `.wrap{flex-wrap:wrap}`, `:grow true` is `.grow{flex-grow:1}`). Each class is emitted once, only if used.

## JavaScript
The script has these sections in order: runtime, state, derived, actions, handlers, view.
- **State.** `const s_<name> = sig(<initial value>)`. Values are immutable: lists are arrays, records are objects, enum values are strings, Int is a JS number (a literal is limited to 2^53-1). Writes replace the value.
- **Derived.** `const d_<name> = drv(() => <expression>)`, created in dependency order, with `link(source, derived)` for each direct read, so a change marks exactly the derived values that depend on it.
- **Actions.** `function a_<name>(p_<param>...) { ... }`. Calls are plain function calls and run inside the handler's batch.
- **Handlers.** `const H = [(el) => { ... }, ...]`, indexed by the number in `data-h-<event>`. One delegated listener per used event type is attached to `#app`; a handler is looked up with `closest('[data-h-<event>]')`. The handler runs inside `batch`, so all writes are flushed together once.
- **Bindings.** For every non-literal prop value: `bind([deps], () => { node.textContent = <expression>; })`. `deps` are the states and derived values the expression reads directly (`Typed.Deps`); the callback runs once at mount and again when any of them changes. A value that reads nothing is assigned once. Handler props have no bindings.
- **Names.** Keel names are mangled injectively into JS names with a prefix per kind (`s_` state, `d_` derived, `a_` action, `p_` parameter, `l_` query binder): `_` becomes `__`, `-` becomes `_h`, `?` becomes `_q`.

### Expressions and actions
Expressions compile through a registry keyed by head, actions through another; every Tier 0 form is covered.
- Arithmetic and comparison use the JS operators; `div` and `mod` are checked helpers that raise a `RangeError` on a zero divisor. `=` and `!=` use `===` for Int, Str, Bool and enums and structural `eq` for lists and records.
- `fmt` becomes string concatenation that always starts with a string literal; `where` is `Array.filter`; `match` over an enum is a chain of conditionals (a `switch` in action position); `field` is property access.
- `set`, `push`, `remove` and `toggle` write the state at the root of the path; a path through fields is an immutable update (`setIn`). `remove` filters by the key field, `push` appends. Writes are visible to later reads in the same handler.

## Runtime
`internal/runtime/runtime.js` is embedded verbatim. It holds signals, derived values with a dirty flag recomputed on demand, `link`, `put` (write and mark), `batch` and `flush`, `bind`, `tpl`, `on` (delegation), and the helpers `eq`, `nextId`, `setIn`, `div`, `mod`. There is no dependency tracking at run time: the compiler emits every edge. A test keeps its size under 2 KB (comments and indentation stripped).

## Not supported yet
Code generation fails, listing the node and path, for `Input`, `Checkbox`, `IconButton`, `If` and `For`, and for writes to the rows of a `For`. They arrive with Tier 0 step 6; the type checker already validates them.

## Testing
Generated pages are tested in three ways: golden files of the three outputs, determinism, and running the page for real under Node in a small dependency-free fake DOM (`testdata/gen/dom`), where scenarios click through the page and assert its text and the number of DOM writes. The Node scenarios are skipped if `node` is not installed.
