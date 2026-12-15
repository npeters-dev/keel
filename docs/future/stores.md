# Stores
> Authority: informational    Tier: 2 (design)    Status: idea, not scheduled

A store is a named group of state, derived values and actions that owns its state: the state is written only by the store's own actions. This document describes the smallest form that gives Keel what Pinia-style stores give an application, and what is left for later. Nothing here is implemented; today every `state`, `derived` and `action` of an `App` is global and any handler may write any state.

## Why
- **Boundaries for agents.** The thesis is that agents work more reliably through one strict representation with structured feedback. A rule "this state is changed only by these actions" is a static guarantee an agent can lean on: to change how a cart works it edits one store, and the checker rejects a handler that bypasses it. `outline` and `inspect` can list a store's API and the places that use it.
- **Structure for larger apps.** The Kanban example ([../../examples/kanban.keel](../../examples/kanban.keel)) is 116 lines with flat declarations. An app ten times that size needs grouping, and later separate files.
- **What Pinia adds beyond this** (devtools, plugins, hydration, async actions) depends on effects, `extern` or a server and is out of scope here.

## Design
```keel fragment
(store :name cart
  (state :name cart-items :type (List Item) :init (list))
  (derived :name cart-count (count cart-items))
  (action :name cart-add (param :name item :type Item)
    (push cart-items item)))
```
- `store` is a named declaration (path `store:cart`). Its children are `state`, `derived` and `action` declarations, and each keeps its own absolute path (`state:cart-items`). A store sits inside the `App` first; at file level once files can import each other.
- **Names stay global and flat.** Inside the store you write the full names, as everywhere else. There is no prefix rule, no qualified name and no implicit scope, so the founding rules hold: calls such as `(cart-add item)` and references such as `cart-count` need no new syntax. Name clashes are the existing E0110.
- **One new rule, checked statically.** A state declared in a store can be written only inside an action declared in the same store (including `push`, `remove`, `toggle` and `set` on its fields). Anything may read it. A `Button :on-click (set cart-items ...)` or an `Input :bind` on a store's state outside the store is an error; the fix is to call an action of the store. This extends the writable-path rule of [../language/expressions.md](../language/expressions.md); a new diagnostic code (proposed: E0407, "state written outside its store") carries the owner and the actions that could do it.
- State declared directly in the `App` stays as it is: the app itself is the default, unrestricted store.
- **Cross-store reads and calls are allowed.** A derived value or an action of one store may read another's state and call its actions. The existing cycle checks (E0404, E0405) already cover cycles across stores.
- **Code generation does not change.** A store flattens to the same signals, derived values and actions; the runtime is untouched. The group exists for the checker, the ops and the reader.

## Forms bound to store state
`:bind` writes state directly, so it cannot target store-owned state. The pattern the Todo already uses is the answer: a local `draft` state in the `App`, bound to the input, and an action of the store that takes it (`(cart-add-note draft)`). Whether that is too clumsy is an open question below.

## Later steps
1. **Persistence.** A prop on a state (`:persist "key"`) saves it to `localStorage` after each change and restores it on load. Every Keel type is JSON-shaped, so this is deterministic. A stored value that does not match the type falls back to the `:init` value, and a version prop on the store can invalidate old data.
2. **Reset.** A generated action per store that sets every state back to its `:init`, which is a constant.
3. **Files.** A store in its own file needs an import form, checking across files, a cache keyed on the files a file depends on, and mutations that keep the whole project error-free. It is the large part of the work and needs its own design (shared with components).
4. **Tooling.** `outline` shows stores as nodes; `inspect store:cart` lists state, derived values, actions, and their users; a warning for an action nobody calls and for state nothing reads.

## Alternatives considered
- **Qualified references** (`cart.count`): dots in names are a lexical error by design (E0003) and `.field` access is sugar the language rejects.
- **A reference form** (`(of cart count)`): possible, but every use grows and calls would need a second form. Worth revisiting only if flat names collide in practice.
- **An automatic prefix** (names inside `cart` become `cart-...` outside): it is implicit scope, which rule 6 forbids.
- **Making all state private by default:** too strict for small apps; the `App` stays unrestricted.

## Evidence to collect first
Build a multi-screen stress-test app with today's language (for example a shop: product list, product page, cart) using an agent that has only the docs and the CLI, and log in the [pressure log](../pressure-log.md) what it did with global state: where it duplicated logic, where it wrote the same state from several places, how long the file became.

## Open questions
- Is "no `:bind` on store state" too strict, or is the draft-state pattern acceptable?
- Does a store need an explicit public surface (`:public`), or is "readable by anyone, writable by its actions" enough?
- Should `derived` values of a store be private to it when only used inside?
