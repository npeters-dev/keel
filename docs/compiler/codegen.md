# Code generation
> Authority: spec    Tier: 0    Status: draft

`internal/gen` compiles a program that passed the checker (`check.Typed`) and a theme into three files. The output is deterministic: the same input gives the same bytes.

| File | Content |
|---|---|
| `index.html` | The document: `<html data-theme="...">`, the title from `App :title`, an empty `<div id="app">`, one `<template>` per view, and the script tag. |
| `app.css` | The theme's custom properties, the base stylesheet for the primitives, then the atomic classes that are used, sorted by class name. |
| `app.js` | The runtime, then state, derived values, actions, handlers and the view wiring, in one function scope. |

`keel build [-o dir] <file>` (the `build` op) writes them (default directory `dist`). The diagnostics are returned as for `check` and nothing is written if there are errors. A program the checker accepts but the generator cannot compile yet fails with the op error `K0007`, listing the unsupported nodes and their paths (see "Not supported yet").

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
- `fmt` becomes string concatenation that always starts with a string literal (an enum value is already its variant name as a string); `where` is `Array.filter`; `match` over an enum is a chain of conditionals (a `switch` in action position); `field` is property access.
- `set`, `push`, `remove` and `toggle` write the state at the root of the path; a path through fields is an immutable update (`setIn`). `remove` filters by the key field, `push` appends. Writes are visible to later reads in the same handler.

## Runtime
`internal/runtime/runtime.js` is embedded verbatim. It holds signals, derived values with a dirty flag recomputed on demand, `link`, `put` (write and mark), `batch` and `flush`, scopes (`scope`, `own`) that `bind` registers its cleanup with, `bind`, `tpl`, `cond` and `each` for `If` and `For`, `reg`, `rowOf` and `rowNow` for row lookup, `on` (delegation, keyboard and IME rules), and the helpers `eq`, `nextId`, `setIn`, `div`, `mod`. There is no dependency tracking at run time: the compiler emits every edge. It is about 2.5 KB minified; [runtime.md](runtime.md) has the budget and the test that keeps the source, with comments and indentation stripped, under 3800 bytes.

## Dynamic parts
- **`If`** emits an anchor comment (`<!--if-->`) and one template per branch. `cond(anchor, deps, () => (test ? 0 : 1), [mountThen, mountElse])` mounts the chosen branch before the anchor.
- **`For`** emits an anchor comment (`<!--for-->`) and one template for the row. `each(anchor, deps, () => list, it => it.<key>, item => row)` reconciles the rows by key; the row function builds a row object, mounts the row template inside a scope and registers the row for its root element.
- **Row variables.** In a binding the row variable `t` is `row<id>.item.v`, where `<id>` is the node id of the `For`; the binding also subscribes to `row<id>.item`. In a handler the row is looked up from the DOM: the handler starts with `const row<id> = rowOf(el, <id>);`, and reads go through `rowNow(row, source, key)` when the rows come from a state list.
- **Write-back.** `ForSources` says which state list the rows come from. A write to a field of a row, such as `:bind (field t done)`, compiles to `put(source, source.v.map(r => r.<key> === row.item.v.<key> ? setIn(r, ["done"], value) : r))`: the row with the same key is replaced and the others are kept, so unchanged rows are not touched.
- **Controls.** `Input` is `<input type="text" aria-label>` with a value binding and an `input` handler that writes `el.value` through its `:bind`; `:on-submit` is the `submit` (Enter) handler. `Checkbox` is `<label><input type="checkbox"><span>text</span></label>` with a `checked` binding and a `change` handler writing `el.checked`. `IconButton` is a button with an `aria-label` and an inline SVG icon (`trash`, `plus`, `check`, `close`).

## Not supported yet
Nothing a checked Tier 0 program can contain. The generator still reports `UnsupportedError` (with node paths, writing nothing) for anything it does not compile; the checker keeps such programs out today, and Tier 1 forms will arrive the same way.

## Testing
Generated pages are tested in four ways, all in `internal/gen`:
- golden files of the three outputs for each program in the table, and determinism;
- every program is run for real under Node in a small dependency-free fake DOM (`testdata/gen/dom`): a scenario of the same name clicks, types and checks through the page and asserts its text, its nodes and the number of DOM writes;
- a mutation table breaks the generated code in specific ways (a subscription that is not removed, a reconciler that never moves rows, a write that is not flushed, a checkbox that always writes true, and so on) and requires the matching scenario to fail, so the scenarios are proven able to detect what they guard;
- a fuzz target generates every program that checks clean.

The Node tests are skipped if `node` is not installed.
