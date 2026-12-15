# Styles and theming
> Authority: spec    Tier: mixed    Status: draft

## Categories vs scales
- Language owns categories (closed set): `space`, `extent`, `text`, `radius`, `elevation`, `weight`, `color`, `font`, and the style prop -> category mapping (`:gap`->space, `:bg`->color...), plus per-category semantic checks.
- Theme owns scales: which keys exist and what they resolve to. The checker validates `:gap 4` against the theme's scale, not a Go constant. `keel schema` lists valid keys.
- Contract (designed for, not enforced): each category has a required key set from the default theme; custom themes extending `default` satisfy it automatically; extra keys are flagged "theme-bound". Reserve a `Contract` field and read scales through one interface.

## Default scales
| Category | Form | Keys | Used by |
|---|---|---|---|
| space | numeric | 0-12 | `:gap :padding :margin` |
| text (font size) | numeric | 1-9 | `:size` |
| radius | numeric | 0-4 | `:radius` |
| elevation | numeric | 0-3 | `:elevation` |
| weight | sym | `regular` `medium` `bold` | `:weight` |
| color | sym (semantic roles) | see default theme below | `:bg :tone` |
| extent (w/h keywords) | sym | `full` `fit` | `:w :h` (Int steps come from `space`; Tier 1: `screen`, `:min-w :max-w`) |

Colors are semantic only (no `blue-500`) so re-theming is a pure variable swap.

## Default theme (embedded, `internal/theme/default.keel`)

One light theme, neutral with a blue accent. It is plain Keel data loaded at startup, not Go constants.

Design choices:
- **Spacing** is linear in 0.25rem steps up to key 6 (1.5rem), then grows (2, 2.5, 3, 4, 5, 6rem) so keys 7-12 cover section-level gaps.
- **Text** scale 1-9 centers on 1rem at key 3 (the body size), with a rough 1.125-1.25 ratio above it. Primitives default to key 3; `Heading` levels 1-6 default to keys 7, 6, 5, 4, 3, 3 and bold weight, all overridable with `:size` and `:weight`.
- **Colors** are semantic roles only. Backgrounds (`:bg`): `surface`, `surface-alt`, `primary`, `danger`. Text (`:tone`): `text`, `muted`, `primary`, `danger`, `on-primary`, `on-danger`. `border` and `focus` are used by primitives' base styles (input outline, focus ring).
- **Contrast** was checked with WCAG relative luminance:

| Pair (fg on bg) | Ratio | Target |
|---|---|---|
| text on surface | 17.7 | 4.5 |
| text on surface-alt | 16.1 | 4.5 |
| muted on surface | 7.7 | 4.5 |
| muted on surface-alt | 7.0 | 4.5 |
| on-primary on primary | 5.2 | 4.5 |
| on-danger on danger | 6.5 | 4.5 |
| primary on surface | 5.2 | 4.5 |
| danger on surface | 6.5 | 4.5 |
| border on surface | 3.7 | 3.0 (UI component boundary) |
| focus on surface | 5.2 | 3.0 |

Tier 1's contrast check will encode these as pairs in the theme (e.g. `(contrast :fg (sym muted) :bg (sym surface) :min 4.5)`), so a custom theme that breaks one fails with E0310.

- **Extent** has only `full` (100%) and `fit` (fit-content). `screen`, `:min-w`, `:max-w` wait for pressure (growth policy).
- **Fonts** are system stacks, used by the base stylesheet only (no author-facing prop in Tier 0).
- **Not in Tier 0:** dark mode, a subtle border color, line-height tokens, transitions.

Listing (the whole file):

```keel
(theme :name default
  (token :category space :key 0 :value "0")
  (token :category space :key 1 :value "0.25rem")
  (token :category space :key 2 :value "0.5rem")
  (token :category space :key 3 :value "0.75rem")
  (token :category space :key 4 :value "1rem")
  (token :category space :key 5 :value "1.25rem")
  (token :category space :key 6 :value "1.5rem")
  (token :category space :key 7 :value "2rem")
  (token :category space :key 8 :value "2.5rem")
  (token :category space :key 9 :value "3rem")
  (token :category space :key 10 :value "4rem")
  (token :category space :key 11 :value "5rem")
  (token :category space :key 12 :value "6rem")

  (token :category text :key 1 :value "0.75rem")
  (token :category text :key 2 :value "0.875rem")
  (token :category text :key 3 :value "1rem")
  (token :category text :key 4 :value "1.125rem")
  (token :category text :key 5 :value "1.25rem")
  (token :category text :key 6 :value "1.5rem")
  (token :category text :key 7 :value "1.875rem")
  (token :category text :key 8 :value "2.25rem")
  (token :category text :key 9 :value "3rem")

  (token :category radius :key 0 :value "0")
  (token :category radius :key 1 :value "0.25rem")
  (token :category radius :key 2 :value "0.5rem")
  (token :category radius :key 3 :value "0.75rem")
  (token :category radius :key 4 :value "9999px")

  (token :category elevation :key 0 :value "none")
  (token :category elevation :key 1 :value "0 1px 2px rgb(0 0 0 / 0.08)")
  (token :category elevation :key 2 :value "0 4px 8px -2px rgb(0 0 0 / 0.12)")
  (token :category elevation :key 3 :value "0 12px 24px -6px rgb(0 0 0 / 0.18)")

  (token :category weight :key (sym regular) :value "400")
  (token :category weight :key (sym medium) :value "500")
  (token :category weight :key (sym bold) :value "700")

  (token :category extent :key (sym full) :value "100%")
  (token :category extent :key (sym fit) :value "fit-content")

  (token :category color :key (sym surface) :value "#ffffff")
  (token :category color :key (sym surface-alt) :value "#f4f4f5")
  (token :category color :key (sym text) :value "#18181b")
  (token :category color :key (sym muted) :value "#52525b")
  (token :category color :key (sym primary) :value "#2563eb")
  (token :category color :key (sym on-primary) :value "#ffffff")
  (token :category color :key (sym danger) :value "#b91c1c")
  (token :category color :key (sym on-danger) :value "#ffffff")
  (token :category color :key (sym border) :value "#85858e")
  (token :category color :key (sym focus) :value "#2563eb")

  (token :category font :key (sym body) :value "system-ui, -apple-system, \"Segoe UI\", Roboto, sans-serif")
  (token :category font :key (sym mono) :value "ui-monospace, SFMono-Regular, Menlo, monospace"))
```

CSS variables: `--space-4`, `--text-5`, `--radius-2`, `--elevation-1`, `--weight-bold`, `--extent-full`, `--color-primary`, `--font-body`. Atomic classes reference them (`.p-4{padding:var(--space-4)}`).

## Theme declaration (flat token nodes, no sugar)
```keel fragment
(theme :name brand :extends default
  (token :category color :key (sym primary)    :value "#7c3aed")
  (token :category color :key (sym on-primary) :value "#ffffff")
  (token :category space :key 4                :value "1rem"))
```
Tier 0 ships only the embedded default theme (same format). Tier 1 adds custom themes, scoped `:theme (sym brand)` on any node (CSS-var cascade), runtime switching `:theme (if dark (sym brand-dark) (sym brand))`, and mode handling later.

## Universal style props
```
layout: :gap :padding :margin :align :justify :w :h :min-w :max-w :grow :wrap
visual: :bg :radius :elevation :border
text:   :size :weight :tone :align-text
(Tier 0 subset: gap padding margin align justify w h grow wrap bg radius elevation size weight tone. `:tone` is the single way to set text color.)
```
Anything else is a schema error. No arbitrary strings.

## Reactive style props (Tier 1)
Style props and `:theme` may take an expression if its value set is statically enumerable (literals combined with `if`/`match`). Computed tokens like `(+ n 1)` are rejected. Codegen emits all candidate classes and a class swap.

## Intrinsic responsiveness (no variants before Tier 2)
`:wrap true` on `HStack`; Tier 1: `Grid :min-col <space token>` (auto-fit columns); `:min-w` / `:max-w`.

## CSS generation
- Tokens compile to CSS variables on `:root[data-theme="x"]`; atomic classes reference vars: `.p-4{padding:var(--space-4)}`.
- One class per property-value pair, emitted only if used, deduplicated, sorted (deterministic output).
- Primitives ship a small base stylesheet with hover, focus-visible, disabled.
- `inspect` returns token, css var and resolved value per property.

## Theme invariants
- Theme defines all required tokens (or extends one that does). Undeclared theme or token references are errors.
- Tier 1: contrast check for each on-X / X pair, WCAG AA 4.5:1. Diagnostic like `E0310 theme brand: on-primary/primary contrast 3.1, need 4.5`.
