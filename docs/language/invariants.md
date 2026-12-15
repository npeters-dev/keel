# Invariants
> Authority: spec    Tier: 0    Status: draft

Each rule carries a severity in the schema table. `check` exits non-zero on errors; `--strict` (Tier 1) also fails on warnings.

Errors (Tier 0):
- Accessibility: interactive nodes need `:label` (visible text vs aria-label declared per kind); images need `:alt`.
- Structure: allowed-children rules (no Button in Button; `If` has `then`/`else`; `For` has one child and requires `:as` and `:key`); props before children; declarations before the single UI root.
- Semantics: every reference resolves; mutation forms only where `Action` is expected; no cycles in `derived` or `action`; `match` exhaustive over enums; `:bind` only on writable paths; `remove`/write-through require the key field; `:bind` on a key field rejected; unique `:id`s.

Warnings (Tier 1): heading levels skipping; zero or multiple h1; theme contrast moves here or stays an error (decide with the contrast check).
