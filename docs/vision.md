# Vision
> Authority: informational    Tier: mixed    Status: draft

Keel is an AI-first, strictly typed UI intermediate representation. `.keel` source compiles to vanilla HTML, atomic CSS and reactive JS (no virtual DOM).

Inspiration: the Ship language (ship-lang.dev): everything is a uniform Node, with built-in inspection.

This is a proof of concept. Goal: show that an agent can read, write and patch UIs more reliably through one strict, uniform representation with structured feedback than through HTML + CSS + JS.

Differentiator (Elm/Svelte/Dioxus exist): Keel is not "a nicer framework". It is an IR designed for agent inspection and patching with structured diagnostics.

## Founding rule: no sugar
The language is written for agents, not humans. It needs strict, easy rules, not readability tricks.
- Everything is a Node. Atoms are the only non-list forms.
- No reader sugar: no quote marks, no `{}` or `[]` literals, no `.field` access, no implicit scope, no comment syntax.
- If a convenience form is ever added (post-PoC, maybe never), it must be a pure reader-level desugaring into the same Nodes, so the checker, IR and codegen never see it.
- When in doubt: fewer syntactic categories, explicit names, one way to write a thing.

The full language contract is in [language/rules.md](language/rules.md).

## Why this should help agents
1. One grammar, so fewer syntax mistakes. Parens are the only structure.
2. Code is data: types, state deps, a11y and styles are queryable without a browser.
3. Surgical, transactional edits with machine-readable diagnostics and suggested fixes.
4. No framework magic: reactivity and layout are explicit edges in the typed IR.

## Technology
Phase 1 in Go (user is most comfortable with it). Phase 2 a Rust port (Vec<Node> arena, enum ADTs, serde) as a learning project. Go structures should mirror idiomatic Rust (arena + tagged unions + side tables).
