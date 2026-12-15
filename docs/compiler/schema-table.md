# Schema table
> Authority: spec    Tier: 0    Status: draft

One declarative table is the single source of truth for: node kinds, props and their types, which slots are Names, allowed children and their order, event payload types per handler prop, token-category mapping per style prop, a11y requirements and rule severities. The structure pass, the checker, the formatter's canonical prop order, `keel schema` and the docs all derive from it. Do not scatter these rules through the checker.

## Principles
- The table is pure data. It authors in Go literals (compile-time typo checks, easy refactors) and exports as JSON via `keel schema`. That JSON is the contract for the Rust port.
- Behavior is referenced BY NAME, never by function value. Hooks live in registries: `internal/check` (type rules) and `internal/gen` (emitters). A self-check test verifies every referenced hook exists, every kind has an example, and every example parses and checks clean.
- Checker, formatter and codegen dispatch on the schema entry (registry), never on a growing `switch`.
- Adding a language form = one table entry + hooks (if any) + golden tests. No grammar change.

## Package layout
```
internal/schema/   data only: KindDef, PropDef, PropType, TypeSpec, groups, categories
internal/check/    rules registry: "field", "fmt", "for-key", ...
internal/gen/      emitters registry: "input", "for", "if", ...
```

## Core types (Go)
Defined in `internal/schema` (`types.go`, `proptype.go`, `typespec.go`). The kinds themselves are in `kinds_ui.go`, `kinds_struct.go`, `kinds_decl.go`, `kinds_types.go` and `kinds_expr.go`; shared style props in `groups.go`; token categories in `categories.go`; the file pseudo-kind in `file.go`.

```go
type KindDef struct {
  Head        string
  Class       Class       // File | UI | Expr | Decl | Type | Struct
  Doc         string
  Example     string      // one node of valid source; checked by tests, shown by `keel schema`
  Props       []PropDef   // own props, in canonical order
  OpenProps   PropType    // non-nil: any other key is allowed with this value type (Record, record)
  Uses        []string    // shared prop groups: box, flow, type
  Children    []Slot      // ordered child slots (UI, Decl, Struct, Expr args)
  Result      TypeSpec    // result type of expression kinds
  Binds       []Bind      // local names this node introduces into scope
  Declares    *Declares   // global names this node adds
  Interactive bool        // needs an accessible name
  HTML        *HTMLSpec   // declarative element: Tag, Class, Attrs, Content (the text prop), BoolAttrs
  Rule, Emit  string      // hook names, implemented outside the package
}

type PropDef struct {
  Key      string
  Type     PropType
  Required bool
  A11y     bool    // a missing required prop is A0101 (accessible name), not E0103
  CSS      string  // style props: the CSS property
  Class    string  // style props: the atomic class prefix
  CSSTrue  string  // Bool props with a Class: the CSS value applied when true
  Doc      string
}

type Slot struct { Role string; Accept Accept; Min, Max int }   // Max < 0: unbounded

// Accept says what may appear in a position (a child slot or a prop value).
type Accept struct {
  Classes []Class   // list nodes whose kind has one of these classes ...
  Heads   []string  // ... or one of these heads ...
  Except  []string  // ... except these heads
  Atoms   []Atom    // atoms accepted: Int, Str, Bool, Ident
  Type    TypeSpec  // expected value type for expressions (used by the type checker)
}

type Bind     struct { Prop string; Type TypeSpec }
type Declares struct { NameProp string; Space Space; Type TypeSpec; Callable bool }  // Space: value | type | theme
```

`Result` replaces the earlier `Overloads []Sig`: in Tier 0 every expression has one signature, given by its slots' `Accept.Type` and its `Result`. Overloads return with Float in Track C.

`PropType` is a sealed set of variants; each has a `Shape()`, the structural form its value may take (used by the structure pass):

| Variant | Meaning | Example |
|---|---|---|
| `Value{T, Const}` | Expression of type T; `Const` means a literal | `:label`, `:init` |
| `Name{Values}` | A declared name, not a reference; `Values` optionally restricts it to a closed set | `:name`, `:as`, `token :category` |
| `TypeExpr` | A type node (an Ident or a type constructor) | `:type` |
| `Token{Categories...}` | Style token drawn from one or more theme categories | `:gap`, `:w` |
| `Handler{Payload}` | An `Action` run on an event; `Payload` is the event payload type (nil in Tier 0) | `:on-click` |
| `Path{T, Writable}` | Path expression | `:bind` |
| `OneOf{Values}` | `(sym name)` from a closed set | `:icon`, `:align` |
| `IntRange{Lo, Hi}` | An Int literal within a range | `:level` |

`TypeSpec` is a sealed set: `Int Str Bool Action Any Displayable`, `TList(T)`, `TVar("T")`, `TElemOf(prop)` (element type of a list-typed sibling prop), `TOfProp(prop)` (the type denoted by a sibling type prop) and `TOfChild(role)` (the type of the expression in a child slot).

Structural shape: `Name` accepts only an Ident; `TypeExpr` accepts an Ident or a Type-class list; every other prop type accepts Int, Str, Bool or Ident atoms and Expr-class lists. A keyword is never a value. Typing (E02xx) is checked later.

## Example entries
```go
{Head: "Button", Class: ClassUI, Interactive: true, Uses: []string{"box"},
  Props: []PropDef{
    reqA("label", Value{T: TStr}, "Visible text; also the accessible name."),
    opt("disabled", Value{T: TBool}, "Disable the button."),
    req("on-click", Handler{}, "The action to run.")},
  HTML:    &HTMLSpec{Tag: "button", Attrs: []Attr{{"type", "button"}}},
  Example: `(Button :label "Go" :on-click (set n (+ n 1)))`}

{Head: "For", Class: ClassUI,
  Props: []PropDef{
    req("each", Value{T: TList(TVar("T"))}, ...),
    req("as", Name{}, ...),
    req("key", Value{T: TAny}, ...)},
  Binds:    []Bind{{Prop: "as", Type: TElemOf("each")}},
  Children: []Slot{uiSlot("body", 1, 1, "If", "For")},   // App is always excluded from UI slots
  Rule: "for-key", Emit: "for"}

{Head: "state", Class: ClassDecl,
  Props: []PropDef{
    req("name", Name{}, ...), req("type", TypeExpr{}, ...),
    req("init", Value{T: TOfProp("type"), Const: true}, ...)},
  Declares: &Declares{NameProp: "name", Space: SpaceValue, Type: TOfProp("type")}}

{Head: "+", Class: ClassExpr,
  Children: []Slot{exprSlot("arg", TInt, 2, 2)}, Result: TInt}
```

## Shared groups and universal props
- Every kind implicitly accepts `:id` and `:note` (both constant Strs).
- Groups, each a list of style props with a token category (or closed symbol set), a CSS property and a class prefix: `box` (`padding margin w h grow bg radius elevation`), `flow` (`gap align justify`), `type` (`size weight tone`). A kind lists the groups it uses in `Uses`.
- Canonical prop order (used by the formatter): `:id`, the kind's own props in declared order, the props of its groups in `Uses` order, `:note`. Props not in the table (record fields, props of unknown kinds) keep their source order after the listed ones. Children follow.
- The set of token categories is closed: `space extent text radius elevation weight color font`. Categories and key forms live in the schema; their scales (which keys exist) live in the theme.

## Hooks needed in Tier 0
Custom type rules (`Rule`): the expression rules `list`, `record`, `sym`, `field`, `fmt`, `match`, `next-id`, `equality` (`=` and `!=`) and one shared `mutation-path` rule for `set push remove toggle`, and the UI rule `for-key`. The checker keeps two registries (expression rules and UI rules); a test fails if the table names a hook that neither contains. Custom emitters (`Emit`): `app`, `heading`, `icon-button`, `input`, `checkbox`, `if`, `for`. Everything else is typed and emitted declaratively through `Slot` types and `HTMLSpec`.

## Self-validation
`schema.Validate()` returns every inconsistency in the table, and a test requires it to be empty. It checks: unique heads and the reserved `file` head; class and capitalization rules; a Doc and an Example on every kind; prop keys unique and not colliding with `id`/`note` or across groups; groups, categories and token categories exist; `Bind`, `Declares` and type references name real props and slots; slot bounds and non-empty `Accept`; hook names well formed; interactive kinds have an `A11y` prop; UI kinds have an `HTMLSpec` or an `Emit` hook, not both. A test in `internal/check` also parses every example and requires it to be structurally clean.

## What the table drives
- Structure pass: unknown head or prop, required props (A0101 for accessible names), slot arity and order, file shape, duplicates. (The parser itself is schema-agnostic and enforces grammar-level rules only: balanced parens, head is an Ident, props before children, unique prop keys.)
- Checker: required props, prop types, slot counts/order, scope (`Binds`, `Declares`), accessibility via `Interactive` and `A11y`.
- Diagnostics: every "unknown X" lists legal alternatives from the table.
- Formatter: canonical prop order.
- Codegen: `HTMLSpec` for simple kinds, style-prop to CSS mapping; hooks only where needed.
- `keel schema`: JSON dump filterable per kind, including each kind's `Example`.

The full Tier 0 contents of the table are listed in [../language/catalogue.md](../language/catalogue.md).
