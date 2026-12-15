# Invariants
> Authority: spec    Tier: 0    Status: draft

Each rule carries a severity in the schema table. `check` exits non-zero on errors; `--strict` (Tier 1) also fails on warnings.

Errors (Tier 0):
- Accessibility: interactive nodes need `:label` (visible text vs aria-label declared per kind) (A0101). There is no image kind yet; `:alt` arrives with it.
- Structure: allowed-children rules (no Button in Button; `If` has `then`/`else`; `For` has one child and requires `:as` and `:key`); props before children; declarations before the single UI root.
- Semantics: every reference resolves; mutation forms only where `Action` is expected; no cycles in `derived` or `action`; `match` exhaustive over enums; `:bind` only on writable paths; `remove`/write-through require the key field; `:bind` on a key field rejected; unique `:id`s.

Warnings (Tier 1): heading levels skipping (W0101); no `h1` (W0102) or more than one (W0103); unused declarations (W0201). Theme contrast is an error (E0310), not a warning, because it is objective.
