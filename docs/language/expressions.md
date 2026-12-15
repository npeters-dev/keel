# Expression language and types
> Authority: spec    Tier: 0    Status: draft

## Types
Tier 0: `Int`, `Str`, `Bool`, `(List T)`, `(Record :field Type ...)`, `(Enum a b c)`, `Action`. Deferred: `Float`, `Option`. No implicit coercion.

## Values and literals (all nodes)
| Value | Form |
|---|---|
| Int, Float, Str, Bool | atoms |
| List | `(list a b c)`, empty `(list)` |
| Record | `(record :id 1 :text "x" :done false)` |
| Enum / token symbol | `(sym active)`, `:tone (sym muted)` |
| Field access | `(field t done)`, chained `(field (field a b) c)` |

Numeric tokens stay plain: `:gap 4`. Empty list and record literals require an expected type (bidirectional checking).

## Action (purity by typing)
Mutation forms return `Action`. Only handler props (`:on-click`, `:on-input`, `:on-submit`, `:on-change`) accept `Action`; every other position expects a value type. "No mutation in render" is a plain type error.

## Scopes
- Global: `state`, `derived`, `action` names.
- Local: names introduced by `:as` (`For`, `where`, `sort-by`, `any`, `all`) and `(param ...)` in actions.
- `event` (deferred to Tier 1): handler payloads (`:on-input`, `:on-change`) are not in Tier 0 since `:bind` covers the Todo. The schema's `Handler{Payload}` type keeps the slot reserved.

## Built-ins
| Group | Forms |
|---|---|
| Arithmetic | `+ - * div mod` (Int only in Tier 0) |
| Compare / logic | `= != < <= > >=`, `and or not` (structural equality) |
| Strings | `fmt`, `trim` (Tier 1: `concat len upper lower contains`) |
| Lists | `count`, `next-id`, `(where :in L :as x pred)` (Tier 1: `empty?`, `sort-by`, `any`, `all`) |
| Control | `(if c a b)` value; `(match x (case (sym v) expr) ...)` enum-only, exhaustive |

- `fmt` is statically checked: placeholder count equals arg count; args must be Int, Float, Str or Bool.
- `next-id list`: max of the `id` field + 1 (or 1) at handler time; element type must be a record with Int `id`.
- Not in the language yet: `map`, `reduce`, lambdas, user functions, `find`/`first`, Option.

## Mutations (all return Action)
```
(set path expr)  (push path expr)  (remove path item)  (remove :by field path item)
(toggle path)    (do a b c)        (when cond action)  (if c actionA actionB)
```
A path is an Ident or `(field path name)`. State initializers must be constants (literals, lists, records, syms); dependent values use `derived`.
- `do`: steps run in order, each sees earlier writes; subscribers run once at handler end. Two `push` calls using `next-id` in one `do` get distinct ids.
- `remove` removes the element whose key equals the item's key (default `id`, or `:by`). Never structural equality.

## Named actions
```keel fragment
(action :name add-todo (when ...))
(action :name delete-todo (param :name t :type Todo) (remove todos t))
```
- Declared inside `App` after `state`/`derived`, before the UI root. Zero or more `param` children, then exactly one body of type `Action`.
- Invoked with a lowercase head: `(add-todo)`, `(delete-todo t)`. Inlined at compile time or emitted once as a named handler. No closures, no recursion; cycles are an error.

## Writable paths (provenance rule for `:bind` and `toggle` on row variables)
A path is writable if its root is:
1. a `state`, or
2. a `For` variable whose `:each` has a single source state list, computed by `source(expr)`:
   - a `state` reference -> that state
   - `where` / `sort-by` -> `source(:in)`
   - a `derived` reference -> `source(` its defining expression `)`
   - `match` / `if` -> the common `source` of ALL branches; if the branches disagree, there is no source
   - anything else (`count`, a literal, a computed list) -> no source

With no source the path is not writable (E0401, with the reason). Example: `visible` in the Todo app is a `match` whose branches are `todos`, `where` over `todos` and `where` over `todos`, so its source is `todos` and `:bind (field t done)` is allowed.

Writes go back to the source list by the `For` `:key`, which must be a plain field path `(field t id)`. `:bind` on the key field is rejected, as is `:bind` on a `derived` or any non-writable path (diagnostic names the reason).

## Typing approach
Bidirectional. `state` and `param` carry explicit types; `derived` types are inferred; expected types flow into list/record/sym literals.
