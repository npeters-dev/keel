# Language rules
> Authority: spec    Tier: 0    Status: draft

## The rules of Keel (the whole language contract)
1. Source is a sequence of nodes. A node is an atom or `(Head prop* child*)`.
2. Atoms: Int, Str, `true`, `false`, Ident, Keyword (`:name`). (Float arrives in Tier 1.)
3. A prop is `:key node`. All props come before all children. Prop keys are unique per node.
4. Head is an Ident. A capitalized head is a UI node or type constructor; a lowercase head is a declaration, form or function.
5. An Ident is a reference to a name in scope, unless the schema marks that slot as a Name (declaration names, `:as`, field names, enum variants in a type).
6. Scope is explicit: iteration and query forms always name their item with `:as`. There is no implicit item.
7. Enum and non-numeric token values are `(sym name)`. Numeric tokens are plain Ints.
8. Every node accepts optional `:id` (stable address) and `:note` (a Str; this is the only comment mechanism).
9. A file may start with `(keel :version N)`; the formatter always emits it. Absent means the current version.
10. The schema table says, per Kind, which props (required/optional, typed) and which children are allowed. Nothing else is legal.

The founding rule (no sugar) is explained in [../vision.md](../vision.md).

## Lexer

Token kinds only: `(`, `)`, Int, Str, Keyword, Ident. (Float is deferred to Tier 1.)
- Keyword: `:` followed by identifier chars.
- Int: digits, or `-` immediately followed by a digit at a token boundary (`-3`). A lone `-` is the operator identifier. The range is -(2^53-1) to 2^53-1 because generated JS uses doubles; a literal outside it is a lexical error.
- Ident: letters, digits, `-`, `_`, `?`, plus the operator identifiers `+ - * / = != < <= > >=`. Starts with a non-digit. `true` and `false` are reserved atoms.
- The dot is not legal in Tier 0 source. `t.done` is a lexical error with the suggestion `(field t done)`. (When Float arrives in Tier 1 it will require a leading digit, `0.5`.)
- Str: double quotes, escapes `\" \\ \n`.
- Whitespace separates tokens. There is no comment token.
- Every node and token carries a span (line, col, endCol).

## Examples (no sugar)

### Counter
```keel
(App :title "Counter"
  (state :name count :type Int :init 0)
  (VStack :gap 4 :padding 6
    (Text :size 5 :text (fmt "Count: {}" count))
    (Button :label "Increment" :on-click (set count (+ count 1)))))
```

### Todo (the same as `examples/todo.keel`)
```keel
(keel :version 1)

(type :name Todo (Record :id Int :text Str :done Bool))

(App :title "Todos"
  (state :name todos :type (List Todo) :init (list))
  (state :name draft :type Str :init "")
  (state :name filter :type (Enum all active done) :init (sym all))
  (derived :name visible
    (match filter
      (case (sym all) todos)
      (case (sym active) (where :in todos :as t (not (field t done))))
      (case (sym done) (where :in todos :as t (field t done)))))
  (derived :name remaining (count (where :in todos :as t (not (field t done)))))
  (action :name add-todo
    (when
      (!= (trim draft) "")
      (do
        (push todos (record :id (next-id todos) :text (trim draft) :done false))
        (set draft ""))))
  (VStack :padding 6 :gap 4
    (Heading :level 1 :text "Todos")
    (HStack :wrap true :gap 2
      (Input :label "New todo" :bind draft :on-submit (add-todo))
      (Button :label "Add" :disabled (= (trim draft) "") :on-click (add-todo)))
    (HStack :gap 2
      (Button :label "All" :on-click (set filter (sym all)))
      (Button :label "Active" :on-click (set filter (sym active)))
      (Button :label "Done" :on-click (set filter (sym done))))
    (For :each visible :as t :key (field t id)
      (HStack :gap 2
        (Checkbox :label (field t text) :bind (field t done))
        (IconButton :label "Delete" :icon (sym trash) :on-click (remove todos t))))
    (If :test (= remaining 0)
      (then (Text :text "All done" :tone (sym muted)))
      (else (Text :text (fmt "{} left" remaining))))))
```

Notes:
- Props before children, always. Leaf UI nodes carry text as `:text`.
- `If` children are `(then node)` and optionally `(else node)`; `For` has exactly one UI child.
- Handler logic used more than once becomes a named `action`, never copy-pasted.
- A `For` body is one element-producing node; wrap an `If` or another `For` in a stack to nest it (see [../../examples/kanban.keel](../../examples/kanban.keel), which nests a `For` in a `For`).
