# Routing
> Authority: informational    Tier: 2 (design)    Status: idea, not scheduled

Routing in Keel is not a router object. A page is already a function of state, so a route is the URL bound to a state, in the same way `:bind` binds an input to a state. This document describes the smallest form that gives an app several addressable pages with the back button and deep links. Nothing here is implemented; today an app has one view and the URL plays no part.

## Why
Single-screen apps make the language look like a toy. Multi-page apps with links, a back button and typed parameters are the next test of the thesis: the compiler can know every page, every link and every parameter, so dead links and wrong parameters can be errors instead of runtime surprises.

## Design
```keel fragment
(type :name Page (Enum home todo about not-found))
(state :name page :type Page :init (sym home))
(state :name todo-id :type Int :init 0)

(routes :state page :fallback (sym not-found)
  (route :page (sym home))
  (route :page (sym about) (seg "about"))
  (route :page (sym todo) (seg "todos") (param :bind todo-id)))
```
- **The URL is a view of state, and state follows the URL.** When `page` or a bound parameter changes, the URL changes (a new history entry); when the URL changes (back button, a typed address, a link opened in a new tab) the states are set. Navigation is therefore just `(set page (sym about))`, and no write rule is needed: a `set` on routed state is a navigation.
- **Structured, not a pattern string.** `(seg "todos")` and `(param :bind todo-id)` are nodes, so the checker can verify them: the bound state must be a state of an Int or Str type, every page appears in at most one `route`, the `:fallback` is a variant of the page type. A pattern string such as `"/todos/:id"` would be a small language inside a string that no pass can see into.
- **Hash mode first.** URLs look like `#/todos/7`. It works from `file://` and needs no server fallback, which matters for output that is opened or committed as plain files (see [build-modes.md](build-modes.md)). History mode (`/todos/7`) needs a server that serves the page for every path and comes later.
- **The initial URL wins.** On load the runtime matches the address. An empty address leaves the `:init` values. A non-empty address that matches no route selects `:fallback`. A parameter that does not parse (`#/todos/abc` for an Int) counts as no match.
- **Titles.** An optional `:title` (a constant Str) on a `route` sets the document title; a reactive title is a separate, later step.

## Links
```keel fragment
(Link :label "About" :to (sym about))
(Link :label (field t text) :to (sym todo) (arg :name todo-id :value (field t id)))
```
- `Link` renders a real `<a href>` so it can be opened in a new tab, and a click sets the page and the arguments without a reload. It needs a `:label` like a button.
- `:to` must be a variant of the routed page type, and the `arg` children must be exactly the parameters of that page's route, with the right types. A link to a page that does not exist, or a missing or mistyped argument, is a type error. Agents cannot write dead links.
- The link to the current page carries `aria-current="page"`, and the base stylesheet styles it. This gives active-link highlighting without reactive style props (the same attribute-and-base-CSS approach would give a `Button` a `:pressed` prop for toggles such as the selected filter of the Kanban example).

## Choosing the view
The view for the current page is chosen with an exhaustive UI form, the counterpart of the expression `match`:
```keel fragment
(Match :on page
  (case (sym home) (VStack ...))
  (case (sym about) (VStack ...))
  (case (sym todo) (VStack ...))
  (case (sym not-found) (Text :text "No such page")))
```
Nested `If`s would work for two pages and become unreadable for more. Exhaustiveness is checked as for `match` (E0205, E0206, E0215). Whether UI cases reuse the `case` head or get their own is open; the machinery is the same as the expression `match`. `Match` is useful beyond routing (any enum-driven view), so it can be added before routing and be judged on its own evidence.

## Runtime and tests
- About 0.5 KB of runtime (reading and writing `location.hash`, a `hashchange` listener, serialization of the route table), included only when an app declares routes. The budget in [../compiler/runtime.md](../compiler/runtime.md) is 3 KB and the runtime is 2.5 KB today, so this wants the "include only what the program uses" step of build modes.
- The fake DOM used by the generator tests needs `location`, `history` and `hashchange`; scenarios cover a click on a link, the back button, a deep link on load, an unknown address, a parameter that does not parse, and a state change from code.

## Left out
- Nested routes and layouts beyond ordinary UI composition (a shell with a `Match` inside it).
- Guards: a `when` in the view or an action covers them; a guard form needs evidence.
- Query strings, scroll restoration, lazy loading and prerendering (the latter two need a bundler or the Go-side evaluator).
- State that belongs to one page is global like all state until components give it a local scope, so a draft survives a navigation unless an action clears it.

## Relation to stores
Routed state is ordinary state, so a store can own it. If a store owns `page`, only that store's actions navigate, which is a useful discipline in larger apps. See [stores.md](stores.md).

## Evidence to collect first
Build the multi-screen stress-test app described in [stores.md](stores.md) with today's language: a page enum and `If`, no URL. Log what it needed: how many pages, how it switched views, whether a back button or a link to one item was missed, whether navigation logic ended up duplicated.

## Open questions
- Reuse `case` for UI cases, or a separate head?
- Is `(arg :name ... :value ...)` the right shape for link parameters, or should a `Link` carry the route's parameters as props?
- Should an unknown address select `:fallback`, or keep the current page and report a diagnostic at run time?
- Hash only, or history mode as a build option?
