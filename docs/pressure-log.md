# Pressure log
> Authority: informational    Tier: mixed    Status: draft

Log every ceiling hit by a stress-test app, an eval task or real use. Nothing is added to the language on a single occurrence unless it is impossible to work around. See [growth-policy.md](growth-policy.md).

## Entry template

```
### <short title>
- Date:
- Needed:
- Workaround (or "impossible"):
- Recurrence (count, and which apps/tasks):
- Candidate form (optional):
```

## Entries

No language ceiling was hit in run 1: every task was written with the existing forms (see [../eval/run-1.md](../eval/run-1.md)). The entries are gaps in the tooling and docs. Each says what was done about it.

### No way to rename a name everywhere
- Date: 2026-12-15
- Needed: rename the state `draft` to `newTodo` and every reference (task `rename-state`).
- Workaround: a `sed` regex over the source. Safe here only because the name never occurs inside a string or as a prop key; the agent checked by counting matches by hand.
- Recurrence: 1 (`rename-state`).
- Candidate form: an op `rename` (`path` of a declaration or a local, `to`) that rewrites every reference using the checker's resolution (`Typed.Refs`) and rejects a name that collides. Not built: one occurrence.

### A file with several errors cannot be repaired one error at a time with the mutation ops
- Date: 2026-12-15
- Needed: fix four errors of two stages (structure, then types) in a file (task `fix-errors`).
- Workaround: editing the file directly with `sed` (the agent), or one `write` that contains every fix. Found first while verifying the task: each `patch` that fixed one error was rejected because other errors remained, and the type errors are not shown until the structure errors are gone.
- Recurrence: 2 (my check of the verifier; the agent avoided the ops entirely). Related to open question 6 (`allowPreexistingErrors`).
- Done in part: one check now shows every error (type pass on the parts free of structure errors) and `fix` repairs everything that has a machine-applicable fix. A file with errors that have no fix still cannot be repaired one error at a time with `patch`; `write` with the whole file, or the source `fix` returns, is the path. Accepting error-reducing mutations was not chosen (it would put a broken file on disk).

### Diagnostics carry edits, but nothing applies them
- Date: 2026-12-15
- Needed: apply the `fix.edits` of diagnostics (3 of the 4 errors in `fix-errors` had exact fixes).
- Workaround: re-typing each fix by hand.
- Recurrence: 1 (`fix-errors`: "a `check --fix`").
- Done: the op `fix` (all machine-applicable fixes, or the ones for given codes or paths; in rounds; written only if no error remains). On the `fix-errors` task it turns the broken file into exactly `examples/todo.keel`.

### A mutation does not show what the file looks like afterwards
- Date: 2026-12-15
- Needed: see where an inserted node landed, and whether canonical printing changed what was written (`write` reorders props: `:gap 4 :padding 6` became `:padding 6 :gap 4`, silently).
- Workaround: `cat` the file; the `outline` slice of the result lists only the edited node and its children.
- Recurrence: 2 (`counter-from-scratch`, `done-counter`).
- Candidate form: a `diff` or `changed` field in mutation results, or the source of the edited node. `dryRun` already returns the whole would-be source.

### The default output format surprises an agent
- Date: 2026-12-15
- Needed: read the output of `check`, `fmt` and `write` in a shell.
- Workaround: `--format text`. Off a terminal the default is JSON, so `fmt` printed a JSON object where the agent expected source text, and `write` printed an envelope.
- Recurrence: 4 (`fix-errors`, `rename-state`, `counter-from-scratch`, `kanban`: "`write` output is a very large JSON blob"); the other three agents were not troubled.
- Done: the CLI defaults to text (`fmt` prints source); JSON with `--format json`; `call` defaults to JSON.

### `fmt` cannot be used as a check
- Date: 2026-12-15
- Needed: know whether a file is canonical (exit code).
- Workaround: read `"changed":true` from the JSON.
- Recurrence: 1 (`rename-state`).
- Done: `fmt --check` exits 1 if the file is not canonical and prints nothing else.

### The type pass is hidden behind structure errors
- Date: 2026-12-15
- Needed: see all errors of a file at once.
- Workaround: fix, re-run, repeat (one extra round in `fix-errors`; the agent guessed the cause).
- Recurrence: 1.
- Done: the type pass now checks every part that is free of structure errors, so one run shows every error (the four errors of `fix-errors` appear together); results carry `skipped: ["types-partial"]` and a note for the parts that were skipped, and `["types"]` after parse errors.

### Two diagnostics for one misspelled required prop
- Date: 2026-12-15
- Needed: `:on-clik` gave E0102 (unknown prop, with the right suggestion) and E0103 (`:on-click` missing); the pair is noisy.
- Workaround: none needed; the fix hint in E0102 was enough.
- Recurrence: 1 (`fix-errors`).
- Done: when an unknown prop is a near miss of a required prop that is missing, E0103 is not reported; the rename fix of E0102 covers it.

### Enum variant written as a bare name
- Date: 2026-12-15
- Needed: `(set filter active)` gave "unknown name" with a list of names in scope, which does not lead to `(sym active)`.
- Done: E0202 now says the name is a variant of the expected enum and carries the fix `(sym active)`.
- Recurrence: 1 (`fix-errors`).

### CLI and docs disagreed about the file argument; help was thin
- Date: 2026-12-15
- Needed: `keel check` with no file (the docs said the file is optional); the flags of `insert`.
- Done: the file is optional in the CLI; `keel help <command>` lists the flags in one style and prints no environment defaults.
- Recurrence: 2 (`fix-errors`, `done-counter`).

### A list expression used twice has no name (kanban)
- Date: 2026-12-15
- Needed: the cards of one column, `(where :in shown :as c (= (field c status) (field col status)))`, are used for the heading count, the empty check and the inner `For`. The agent wrote it three times (the inner `For` and twice more for the count and the empty test).
- Workaround: repeat it. A `derived` cannot take a parameter and there is no local binding.
- Recurrence: 1. This is the pressure that components, or a local `let`, would relieve (Tier 2 for components).
- Candidate form: a way to name a value inside a node (an `:as`-style binding on `If` or on a column node), or a derived value with parameters. Not built.

### An action cannot write through a row parameter (kanban)
- Date: 2026-12-15
- Needed: one action `move-card` taking a card row and changing its status; the priority cycle and the moves are the same shape three times.
- Workaround: the logic sits inline in the `For`, where `:bind`/`set` on a row field is allowed. Passing the row to a named action makes it a copy, and writing it is E0401, which the agent found only by reading "Writable paths".
- Recurrence: 1. The generator already writes rows back by key in handlers, so the restriction is in the checker and the language rule, not in the runtime.
- Candidate form: allow writes through an action parameter that is a `For` row (by-reference rows). Needs a decision in expressions.md. Not built.

### Constant data has to be mutable state (kanban)
- Date: 2026-12-15
- Needed: the three column names and statuses as fixed data to loop over.
- Workaround: a `state` list that nothing ever changes; a `derived` list literal needs an expected type.
- Recurrence: 1.
- Candidate form: a `const` declaration, or typing list literals in `derived`. Not built.

### Enum values cannot be formatted (kanban)
- Date: 2026-12-15
- Needed: a label such as `Priority: high` from an enum value.
- Workaround: a `match` that returns a string for each variant (three arms, written for each use).
- Recurrence: 1.
- Done: `fmt` displays an enum value as its variant name (checker rule and a generator scenario).

### Counting by a field needs one derived value per value (kanban)
- Date: 2026-12-15
- Needed: the number of cards per status.
- Workaround: a `derived` with `count` and `where` for each status.
- Recurrence: 1.
- Candidate form: a group-by or `count-by`. Not built.

### A no-op needs an arm (kanban)
- Date: 2026-12-15
- Needed: `match` over an enum where some variants do nothing (the button is disabled there anyway).
- Workaround: same-value sets such as `(sym done)` for `(sym done)`.
- Recurrence: 1.
- Candidate form: a `(do)` with no steps, or a `noop`. Not built.

### The selected filter cannot be shown (kanban)
- Date: 2026-12-15
- Needed: show which of `All` and `High priority` is selected (a style or `aria-pressed`).
- Workaround: none.
- Recurrence: 1. This is the evidence for reactive style props and `bindClass` in Tier 1 track B.

### No warning for an unused state or derived value (kanban)
- Date: 2026-12-15
- Needed: a sanity check on a larger program.
- Recurrence: 1. Belongs to the warnings of Tier 1 A2.

### Missing docs
- Date: 2026-12-15
- Needed: an example of filtering a list in place (`set` with `where`); a quick start; (wish) a `keel new` template.
- Done: the first two (expressions.md, README). `keel new` not built.
- Recurrence: 1 each.
- Also from `kanban`: the catalogue does not list the colour keys (`tone (sym muted)` was known only from the Todo; `keel schema` has them), and it describes the `For` key as a field path while the checker wants exactly `(field row name)` on the row variable. Both were fixed in the documentation audit (the catalogue lists the color roles and the `For` key rule), and `keel schema` now also includes the token keys of the theme in scope (a `tokens` member of the one JSON document), which the docs had promised.
