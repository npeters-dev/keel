# Growth policy
> Authority: spec    Tier: mixed    Status: draft

Keep the language small and add things deliberately.

The grammar is frozen. The language grows only by adding Kinds to the schema table, one at a time, driven by evidence.

## Pressure log
Whenever a stress-test app, an eval task or real use hits a ceiling, record an entry in [pressure-log.md](pressure-log.md):
- What was needed.
- The workaround used (or "impossible").
- How often it recurred.
- Which tasks/apps hit it.

Nothing is added on a single occurrence unless it is impossible to work around.

## Admission criteria for a new form
1. It cannot be expressed reasonably with existing forms.
2. It is a node: no new token kinds, no new syntax, no sugar.
3. It has exactly one typed definition in the schema table, including its diagnostics and legal-alternatives data.
4. It stays analyzable: no lambdas, no recursion, no hidden scope; dependency graph, `inspect` and writable-path analysis keep working.
5. It has golden tests (parse/fmt, diagnostics, generated output) and at least one example using it.
6. It is additive within a language version, or bumps the version.

## Versioning
- `(keel :version N)` per file; `keel schema` reports the version and which Kinds exist in it.
- Additions within a version are additive only. Breaking changes bump the version and ship with a `keel migrate` plan (Tier 1+).

## Ranked backlog (ordered by the pressure log, not by guess)
Seed candidates already identified, unranked until evidence arrives. Evidence so far is in [pressure-log.md](pressure-log.md): the mini eval found no language ceiling in five small tasks, and the Kanban example found these, one occurrence each: naming an expression used more than once, writing through a row parameter of an action, constant data, formatting enums, count-by-field and no-op `match` arms.
- `map`, `find`/`first` and `Option` (with `match` on Option)
- sort direction, number/date formatting
- `Grid :min-col`, responsive variants
- custom themes + contrast check, reactive style props
- user-defined components, `extern`, theme contract
- async/effects
- stores and routing: Tier 2, designed in [future/stores.md](future/stores.md) and [future/routing.md](future/routing.md); they enter through the evidence of a multi-screen stress-test app

## "Not yet" list
Considered and deliberately rejected for now, with the reason, so debates do not recur:
- Lambdas / user functions: breaks analyzability; revisit only through a typed, non-recursive form.
- Reader sugar of any kind: violates the founding rule.
- Raw CSS / JS escape hatch: use `extern` (Tier 2) so unchecked boundaries stay visible.
- Per-field reactivity: not needed to prove the concept.
- Comment syntax: use the `:note` prop.

## Stress-test apps (feed the pressure log before building the checker)
Write by hand in the final syntax, no tooling: (1) a form with validation and submit state, (2) a master/detail list with a selected item, (3) tabs or a settings page with a theme toggle. Record every workaround in the pressure log.
