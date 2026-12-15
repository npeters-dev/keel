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
- Candidate form: accept a mutation when it adds no error and removes at least one; or a `fix` op that applies the diagnostics' machine-applicable edits (next entry). The `skipped: ["types"]` note, built now, makes the staging visible but does not remove the problem.

### Diagnostics carry edits, but nothing applies them
- Date: 2026-12-15
- Needed: apply the `fix.edits` of diagnostics (3 of the 4 errors in `fix-errors` had exact fixes).
- Workaround: re-typing each fix by hand.
- Recurrence: 1 (`fix-errors`: "a `check --fix`").
- Candidate form: an op `fix` (all machine-applicable fixes, or the ones for given codes or paths), through the same checked-write path as the other mutations. Not built.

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
- Recurrence: 3 (`fix-errors`, `rename-state`, `counter-from-scratch`); the other two agents were not troubled.
- Candidate form: default to text for the CLI and keep JSON for `--format json`, `call` and MCP; or make `fmt` print source in both formats. A decision, not built: JSON by default was chosen for programs.

### `fmt` cannot be used as a check
- Date: 2026-12-15
- Needed: know whether a file is canonical (exit code).
- Workaround: read `"changed":true` from the JSON.
- Recurrence: 1 (`rename-state`).
- Candidate form: `fmt --check`. Not built.

### The type pass is hidden behind structure errors
- Date: 2026-12-15
- Needed: see all errors of a file at once.
- Workaround: fix, re-run, repeat (one extra round in `fix-errors`; the agent guessed the cause).
- Recurrence: 1.
- Done: results now carry `skipped: ["types"]` and a note in the text form. Candidate beyond that: type check the subtrees that are structurally valid.

### Two diagnostics for one misspelled required prop
- Date: 2026-12-15
- Needed: `:on-clik` gave E0102 (unknown prop, with the right suggestion) and E0103 (`:on-click` missing); the pair is noisy.
- Workaround: none needed; the fix hint in E0102 was enough.
- Recurrence: 1 (`fix-errors`).
- Candidate form: merge them, or have E0103 point at the near-miss. Not built.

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

### Missing docs
- Date: 2026-12-15
- Needed: an example of filtering a list in place (`set` with `where`); a quick start; (wish) a `keel new` template.
- Done: the first two (expressions.md, README). `keel new` not built.
- Recurrence: 1 each.
