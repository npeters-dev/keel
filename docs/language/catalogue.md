# Tier 0 catalogue
> Authority: spec (maintained by hand; checked against the schema table by `internal/doctest`; becomes generated in Tier 1)    Tier: 0    Status: draft

Prop notation: `name: Type` required, `name?: Type` optional. `const` = literal only. Every kind also takes `:id` and `:note`.

## File (pseudo-kind `file`)
Slots in order: `keel` (0..1), then any number of `type` / `theme`, then exactly one `App`. Stray top-level nodes are errors.

## UI kinds
| Kind | Props | Children | Groups | HTML |
|---|---|---|---|---|
| `App` | `title?: Str const` | decls (`state` `derived` `action`) 0..n, then one UI root | none | root container, sets document title |
| `VStack` | | UI 0..n | box, flow | `<div class="v-stack">` |
| `HStack` | `wrap?: Bool const` | UI 0..n | box, flow | `<div class="h-stack">` |
| `Text` | `text: Str` | none | box, type | `<p>` |
| `Heading` | `level: 1..6 const`, `text: Str` | none | box, type | `<h1>`..`<h6>` by level (emit hook) |
| `Button` | `label: Str` (a11y), `disabled?: Bool`, `on-click: Action` | none | box | `<button type="button">` |
| `IconButton` | `label: Str` (a11y, becomes aria-label), `icon: sym in {trash plus check close}`, `disabled?: Bool`, `on-click: Action` | none | box | `<button aria-label>` + inline icon |
| `Input` | `label: Str` (a11y, aria-label), `bind: writable Str path`, `on-submit?: Action` | none | box | `<input type="text">` (emit hook) |
| `Checkbox` | `label: Str` (a11y), `bind: writable Bool path` | none | box | `<label><input type="checkbox"><span>text</span></label>` (emit hook) |
| `If` | `test: Bool` | `then` 1, `else` 0..1 | none | anchor comments, no element (emit hook) |
| `For` | `each: List T`, `as: Name`, `key: (field row name)` (Int or Str field of the row) | one UI that produces an element (not `If`, not `For`, never `App`) | none | anchor comments, no element (emit hook) |

A `For` body must be an element-producing kind so each row has one root node for the reconciler; wrap `If`/`For` in a `VStack` or `HStack` to nest them. (Tier 1 can relax this with per-row anchor pairs.)

Interactive kinds (need an accessible name, no nesting of interactive inside interactive): `Button IconButton Input Checkbox`.

Every UI element carries `data-k="<path or :id>"` in Tier 0 (cheap, for tooling; a release build flag can strip it later).

## Struct kinds
| Kind | Props | Children |
|---|---|---|
| `then` | | one UI |
| `else` | | one UI |
| `case` | | pattern (`sym`), then an expression (used by `match`) |
| `param` | `name: Name`, `type: TypeExpr` | none |

`param` introduces a local name of its type (via `Binds`).

## Declarations
| Kind | Props | Children | Declares |
|---|---|---|---|
| `type` | `name: Name` | one type node | type name |
| `state` | `name: Name`, `type: TypeExpr`, `init: const of :type` | none | global name of `:type` |
| `derived` | `name: Name` | one expression | global name of the expression's type |
| `action` | `name: Name` | `param` 0..n, then one body of type `Action` | callable `(name params...) -> Action` |
| `theme` | `name: Name`, `extends?: Name` | `token` 0..n | theme name (Tier 0: only the embedded `default`) |
| `token` | `category: name in {space extent text radius elevation weight color font}` (a bare identifier, not a `sym`), `key: Int or sym const`, `value: Str const` | none | theme entry |
| `keel` | `version: Int const` | none | file version |

## Types (Class Type)
Atoms in type positions: `Int` `Str` `Bool`. Constructors: `(List T)`, `(Record :field Type ...)` (open props, each a field), `(Enum a b c)` (variants are Names, at least one). `Action` is an internal type, not writable in Tier 0 source.

## Expression kinds
| Group | Kinds | Typing |
|---|---|---|
| Values | `list` (0..n of T), `record` (open props, fields typed by expected Record), `sym` (one Name, checked against the expected Enum or token set), `field` (path expr, Name) | hooks: `list` `record` `sym` `field` |
| Arithmetic | `+ - * div mod` | `(Int Int) -> Int` |
| Compare | `= !=` | `(T T) -> Bool`; `< <= > >=`: `(Int Int) -> Bool` |
| Logic | `and or` `not` | `(Bool Bool) -> Bool`, `(Bool) -> Bool` |
| Strings | `fmt` (const Str, then args of Int/Str/Bool or an enum, shown as its variant name; placeholder count must match), `trim` | `fmt`: hook; `trim`: `(Str) -> Str` |
| Lists | `count`, `next-id`, `where` (`in`, `as`, one Bool child) | `count`: `(List T) -> Int`; `next-id`: hook (needs record with Int `id`); `where`: `-> List T` |
| Control | `if` `(Bool T T) -> T`, `match` (scrutinee then `case` 1..n, enum-only, exhaustive), `case` | `match`: hook |
| Mutations (`-> Action`) | `set` (writable path, T), `push` (writable `List T` path, T), `remove` (writable `List T` path, T; optional `:by Name`), `toggle` (writable Bool path), `do` (Action 1..n), `when` (Bool, Action) | hook: path writability |
| Action call | any lowercase head naming a declared `action`, positional args typed by its `param`s | resolved from scope |

Hooks (Tier 0): `list record sym field fmt match next-id for-key` plus one shared `mutation-path` rule for `set push remove toggle`. Emitters: `app heading icon-button input checkbox if for`.

## Style groups (props accepted per group)
| Group | Props | Token category / values | CSS | Class |
|---|---|---|---|---|
| `box` | `padding` `margin` | space (Int 0-12) | `padding` `margin` | `p-N` `m-N` |
| | `w` `h` | `space` (Int step) or `extent` (sym `full` `fit`) | `width` `height` | `w-X` `h-X` |
| | `grow` | `Bool const` | `flex-grow` | `grow` |
| | `bg` | color (sym) | `background-color` | `bg-X` |
| | `radius` | radius (Int 0-4) | `border-radius` | `r-N` |
| | `elevation` | elevation (Int 0-3) | `box-shadow` | `e-N` |
| `flow` | `gap` | space (Int 0-12) | `gap` | `gap-N` |
| | `align` | sym `start` `center` `end` `stretch` | `align-items` | `al-X` |
| | `justify` | sym `start` `center` `end` `between` | `justify-content` | `ju-X` |
| `type` | `size` | `text` (Int 1-9) | `font-size` | `fs-N` |
| | `weight` | sym `regular` `medium` `bold` | `font-weight` | `fw-X` |
| | `tone` | color (sym) | `color` | `tone-X` |

The default theme's color roles: `bg` takes `surface`, `surface-alt`, `primary` or `danger`; `tone` takes `text`, `muted`, `primary`, `danger`, `on-primary` or `on-danger` (`keel schema` lists the keys of the theme in scope).

`wrap` is an `HStack` prop (not a style-group prop); like `grow` it is a Bool that adds a class (`wrap`) when true. Values resolve through the active theme's scale, so valid keys come from the theme data.
