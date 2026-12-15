# Expression language and types
> Authority: spec    Tier: 0    Status: draft

## Types
Tier 0: `Int`, `Str`, `Bool`, `(List T)`, `(Record :field Type ...)`, `(Enum a b c)`, `Action`. Deferred: `Float`, `Option`. No implicit coercion.

## Values and literals (all nodes)
| Value | Form |
|---|---|
| Int, Str, Bool | atoms (Float arrives in Tier 1) |
| List | `(list a b c)`, empty `(list)` |
| Record | `(record :id 1 :text "x" :done false)` |
| Enum / token symbol | `(sym active)`, `:tone (sym muted)` |
| Field access | `(field t done)`, chained `(field (field a b) c)` |

Numeric tokens stay plain: `:gap 4`. Empty list and record literals require an expected type (bidirectional checking).

## Action (purity by typing)
Mutation forms return `Action`. Only handler props (`:on-click` and `:on-submit`; `:on-input` and `:on-change` arrive with event payloads in Tier 1) accept `Action`; every other position expects a value type. "No mutation in render" is a plain type error.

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

- `fmt` is statically checked: placeholder count equals arg count; args must be Int, Str, Bool or an enum value, which is shown as its variant name (Float arrives in Tier 1). A list or a record is not displayable (E0211).
- `next-id list`: max of the `id` field + 1 (or 1) at handler time; element type must be a record with Int `id`.
- Not in the language yet: `map`, `reduce`, lambdas, user functions, `find`/`first`, Option.

## Mutations (all return Action)
```
(set path expr)  (push path expr)  (remove path item)  (remove :by field path item)
(toggle path)    (do a b c)        (when cond action)  (if c actionA actionB)
```
A path is an Ident or `(field path name)`. A list is filtered in place by setting it to a `where` over itself: `(set todos (where :in todos :as t (not (field t done))))` keeps the open todos. State initializers must be constants (literals, lists, records, syms); dependent values use `derived`.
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

## Runtime values
Generated code represents Int as a JavaScript number (literals are limited to 2^53-1), lists as arrays, records as objects and enum variants as strings. `div` and `mod` raise a `RangeError` when the divisor is zero. The keys of a `For` must be unique among the items of the list it iterates; a duplicate key raises an `Error` at run time (the checker cannot see list contents). See [../compiler/codegen.md](../compiler/codegen.md).

## Type rules (as implemented)
Checking is staged, but a stage does not hide the next: parse errors stop the type pass, structure errors only make it skip the parts that contain them (see [diagnostics.md](diagnostics.md)), so one run shows every error and one mistake is reported once.

- **Types are nominal when declared and structural when inline.** `(type :name Todo (Record ...))` makes a type named `Todo` that equals only itself; an inline `(Record ...)` or `(Enum ...)` equals any inline type with the same fields or variants. A declared record or enum may refer to itself (for example through a `List`). The basic types are `Int`, `Str`, `Bool`; `Action` is not a value type. The names `Int Str Bool Action List Record Enum` cannot be declared.
- **Expected types flow inward.** A declared type, a field type, an action parameter or an earlier operand is the expected type of the next expression. `(list)`, `(record ...)` and `(sym ...)` need an expected type (E0208); an item of a non-empty `(list ...)` fixes the element type when none is expected.
- **Type variables** in the table (such as `T` in `if` or `=`) bind on first use within one node: `(= a b)` takes `b`'s type from `a`.
- **Records.** A record literal names every field exactly once: unknown fields are E0204 and missing fields E0213. `(field r name)` needs a record (E0203) with that field (E0204).
- **`match`** scrutinizes an enum, every variant exactly once (E0205, E0215, E0206), and all arms have one type, also when the arms are actions.
- **`=` and `!=`** compare two values of the same type; actions cannot be compared.
- **`fmt`** needs one `{}` per argument (E0210) and Int, Str, Bool or enum arguments (E0211); an enum value is shown as its variant name.
- **Derived values** are inferred in dependency order whatever the declaration order; a cycle is E0404 and a derived value cannot be an Action.
- **State initial values** have the declared type and are constants: literals, `(list ...)`, `(record ...)` and `(sym ...)` of constants (E0207).
- **Actions** are checked with their parameters in scope. A call checks its argument count (E0212) and types. Calls between actions must not form a cycle (E0405). The call graph is the only thing an action's body adds beyond its own writes.
- **Writes.** A path is writable if its root is a state, or a field of a `For` row whose rows come from a single state list. A derived value, an action parameter (a copy) and a `where` binder are not (E0401). A row cannot be replaced as a whole, only written field by field, and the field named by the `For :key` cannot be written at all (E0402).
- **`For`.** `:key` is exactly `(field row name)` for the For's own row (E0403) and the field is an Int or Str field (E0406). The state list the rows come from, `ForSources`, is computed once for each For (see "Writable paths").
- **`next-id` and `remove`** need records with an Int or Str key field: `id` unless `remove :by` names another (E0406, E0204).
- **Style props** take literals checked against the theme: an Int step must exist in one of the prop's Int categories, a `(sym x)` in one of its symbol categories (E0301); the wrong form is E0302, including a bare name where `(sym x)` is needed (with a fix); anything computed is E0207 until reactive style props arrive in Tier 1. Closed symbol sets such as `:icon` and `:align` report E0206; `:level` is an Int literal from 1 to 6.
- **Const props** (`:title`, `:wrap`, `:grow`, `:id`, `:note`) must be literals: a non-literal is E0207 only, without a second type error.

## What the checker produces
`check.Typed` holds side tables indexed by node, so the tree is never modified:
- `Types`: the type of every expression node.
- `Refs`: what each identifier refers to (state, derived, parameter or local) and where it was declared.
- `Calls`: action call node to action declaration.
- `Deps`: for each reactive expression root (a UI prop value or a derived value), the states and derived values it reads directly. Handlers have none, since they read state when they run.
- `DerivedOrder`: derived values with dependencies first, for code generation.
- `ForSources`: for each `For`, the state list its rows come from and its key field, or the reason there is none.

