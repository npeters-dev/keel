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
```go
type KindDef struct {
  Head        string      // "Button", "state", "+"
  Class       Class       // UI | Expr | Decl | Type | Struct
  Doc         string
  Example     string      // minimal valid source; golden-tested; shown by `keel schema`
  Props       []PropDef   // canonical order = formatter order
  Uses        []string    // shared prop groups, e.g. "style"
  Children    []Slot      // ordered child slots (UI, Decl, Struct, Expr args)
  Overloads   []Sig       // result typing for Expr kinds
  Binds       []Bind      // local names this node introduces into scope
  Declares    *Declares   // global names this node adds (state, derived, action, type)
  Interactive bool        // accessibility: must have an accessible name
  HTML        *HTMLSpec   // declarative tag/attrs for simple kinds
  Rule, Emit  string      // optional custom hooks, by name
}

type PropDef struct {
  Key      string
  Type     PropType
  Required bool
  A11y     bool           // missing => accessibility diagnostic, not a plain missing-prop one
  Doc      string
}

type Slot struct {          // one position in the child sequence
  Role     string           // "body", "then", "param", "arg", "pred"
  Accept   Accept           // a Class, specific heads, or Expr(TypeSpec)
  Min, Max int              // Max -1 = unbounded
}

type Bind     struct { Prop string; Type TypeSpec }               // e.g. {"as", Elem("each")}
type Declares struct { NameProp string; Type TypeSpec }           // e.g. {"name", Prop("type")}
type Sig      struct { Params []TypeSpec; Ret TypeSpec }          // overload
```

`PropType` (tagged union):

| Variant | Meaning | Example |
|---|---|---|
| `Value{T, Const}` | Expression of type T; `Const` means literal only | `:label`, `:init` |
| `Name` | A declared name, not a reference | `:name`, `:as` |
| `TypeExpr` | A type node | `:type` |
| `Token{Categories...}` | Style token drawn from one or more theme categories (Int or sym keys) | `:gap`, `:w` |
| `Handler{Payload}` | `Action` with an event payload type | `:on-input` |
| `Path{T, Writable}` | Path expression | `:bind` |
| `OneOf{values}` / `IntRange{lo,hi}` | Closed sym set / int range | `:icon`, `:level` |

`TypeSpec`: `Int Float Str Bool Action`, `List(T)`, `Var("T")`, `Elem(prop)` (element type of a sibling list prop), `Prop(prop)` (the type denoted by a sibling prop), `Any`, `Displayable`.

## Example entries
```go
Button: {Head:"Button", Class:UI, Interactive:true, Uses:{"style"},
  Props:{
    {Key:"label",    Type:Value(Str), Required:true, A11y:true},
    {Key:"disabled", Type:Value(Bool)},
    {Key:"on-click", Type:Handler(nil), Required:true}},
  HTML:&HTMLSpec{Tag:"button"},
  Example:`(Button :label "Go" :on-click (set n (+ n 1)))`}

For: {Head:"For", Class:UI, Uses:{"style"},
  Props:{
    {Key:"each", Type:Value(List(Var("T"))), Required:true},
    {Key:"as",   Type:Name, Required:true},
    {Key:"key",  Type:Value(Any), Required:true}},
  Binds:{{Prop:"as", Type:Elem("each")}},     // t : T inside the body and :key
  Children:{{Role:"body", Accept:Class(UI), Min:1, Max:1}},
  Rule:"for-key", Emit:"for"}                 // key must be a plain field path

where: {Head:"where", Class:Expr,
  Props:{{Key:"in", Type:Value(List(Var("T"))), Required:true},
         {Key:"as", Type:Name, Required:true}},
  Binds:{{Prop:"as", Type:Elem("in")}},
  Children:{{Role:"pred", Accept:Expr(Bool), Min:1, Max:1}},
  Overloads:{{Ret:List(Var("T"))}}}

state: {Head:"state", Class:Decl,
  Props:{{Key:"name", Type:Name, Required:true},
         {Key:"type", Type:TypeExpr, Required:true},
         {Key:"init", Type:Value(Prop("type"), Const:true), Required:true}},
  Declares:&Declares{NameProp:"name", Type:Prop("type")}}

"+": {Head:"+", Class:Expr,
  Children:{{Role:"arg", Accept:Expr(Int), Min:2, Max:2}},
  Overloads:{{Params:{Int,Int}, Ret:Int}, {Params:{Float,Float}, Ret:Float}}}
```

## Shared groups and universal props
- Every kind implicitly gets `:id` and `:note`.
- Group `style`: token props, each declared as `{Key:"gap", Type:Token("space"), CSS:"gap"}`. Tier 0 keys: `gap padding margin align justify w h grow wrap bg radius elevation size weight tone` (`:fg` dropped: `:tone` is the one way to set text color; `:min-w :max-w :border :align-text` are later).
- Canonical prop order (formatter): `:id`, the kind's own props in declared order, style-group props in declared order, `:note`. Children follow.

## Hooks needed in Tier 0
Custom type rules: `field`, `record`, `list`, `match`/`case`, `fmt`, `set`/`push`/`remove`/`toggle` (path typing and writability), `next-id`, `for-key`. Custom emitters: `if`, `for`, `input`, `checkbox`. Everything else is typed and emitted declaratively.

## What the table drives
- Structure pass: unknown head or prop, required props, slot arity and order, file shape. (The parser itself is schema-agnostic and enforces grammar-level rules only: balanced parens, head is an Ident, props before children, unique prop keys.)
- Checker: required props, prop types, slot counts/order, scope (`Binds`, `Declares`), accessibility via `Interactive` and `A11y`.
- Diagnostics: every "unknown X" lists legal alternatives from the table.
- Formatter: canonical prop order.
- Codegen: `HTMLSpec` for simple kinds, style-prop to CSS mapping; hooks only where needed.
- `keel schema`: JSON dump filterable per kind, including each kind's `Example`.

The full Tier 0 contents of the table are listed in [../language/catalogue.md](../language/catalogue.md).
