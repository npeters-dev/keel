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
- Recurrence: 2 (`counter-from-scratch`, `done-counter`). The baseline experiment found the opposite complaint about the same output: see "A mutation does not say plainly that the file is fine".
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
- Recurrence: 7 of the 12 reports of the baseline experiment mention it, across four different tasks (`todo-clear-done` x2: the "done" predicate written twice and no shared "completed" list; `done-counter` x2; `fix-errors`: `(trim draft)` twice; `kanban` x2: the column filter three times), and the Todo example itself repeats the `where`. This is evidence from more than one app, so it meets the growth policy's bar. It is the pressure that components, or a local `let`, or a derived value with a parameter, would relieve.
- Candidate form: a way to name a value inside a node (an `:as`-style binding on `If` or on a column node), or a derived value with parameters. Not built.

### An action cannot write through a row parameter (kanban)
- Date: 2026-12-15
- Needed: one action `move-card` taking a card row and changing its status; the priority cycle and the moves are the same shape three times.
- Workaround: the logic sits inline in the `For`, where `:bind`/`set` on a row field is allowed. Passing the row to a named action makes it a copy, and writing it is E0401, which the agent found only by reading "Writable paths".
- Recurrence: 5 (the Kanban in run 2, both Kanban trials of the first baseline round, and both of the second, by another model, which also repeated the card controls once per column; its agents named "components or a row-scoped action"). One app so far. The generator already writes rows back by key in handlers, so the restriction is in the checker and the language rule, not in the runtime.
- Candidate form: allow writes through an action parameter that is a `For` row (by-reference rows). Needs a decision in expressions.md. Not built.

### Constant data has to be mutable state (kanban)
- Date: 2026-12-15
- Needed: the three column names and statuses as fixed data to loop over.
- Workaround: a `state` list that nothing ever changes; a `derived` list literal needs an expected type.
- Recurrence: 3 (the same Kanban app: run 2 and both baseline trials; both trials also repeated the literal `3` of the limit in two places).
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

## Baseline experiment, Keel arm (12 trials, see [../eval/run-3.md](../eval/run-3.md))
Counts are reports out of 12 (six tasks, two fresh agents each) unless said otherwise.

### A mutation does not say plainly that the file is fine
- Date: 2026-12-15
- Needed: after `write`, `insert` or `fix`, know at a glance that the change was applied and the file checks clean.
- Workaround: running `check` again (several agents did) or `cat`-ing the file. `write` printed `created <hash>` followed by an outline listing; `fix` printed the applied fixes, `applied <hash> -> <hash>` and an outline. Agents called the hash unexplained and the outline noise, and asked for "written, check: ok" or a short diff.
- Recurrence: 6 of 12 (`counter` x2, `kanban` x2, `fix-errors` x2). Earlier runs asked for the opposite (see the result, not only the outline): the output wants a summary line first and the outline as an option.
- Candidate form: a first line such as `applied: app.keel checks clean (hash a -> b)` in the text form, the outline only on request (`--outline`) or limited to the edited node, and the fixes of `fix` shown as a short diff. A decision about the text form, not built.

### There is no way to try the behavior of a Keel page
- Date: 2026-12-15
- Needed: click a button or type into the page and see the result, to check what the code does.
- Workaround: none. None of the 12 agents ran the page; all stopped at `check` and `build` and said so ("I did not run the page"). Two asked for it explicitly (`counter` trial 2, `kanban` trial 1: "a headless run").
- Recurrence: 12 of 12 did not run it; 2 asked. Second round (another model): again 0 of 12 ran it and 2 asked; in the plain-web arm 12 of 14 reports asked for the smoke tool to click, and about seven wrote their own interaction check or DOM mock. Behavior testing is wanted in both modes.
- Candidate form: an op that runs the compiled page in a headless DOM and reports its text after a list of events. The generated pages already run under Node in the fake DOM of the tests, so a Go-free implementation exists; a Go-side evaluator is Tier 2 in [../scope.md](scope.md).

### `fmt --check` does not show what differs
- Date: 2026-12-15
- Needed: see why a file is not canonical (after a rename the longer name pushed a line over the width).
- Workaround: `keel fmt app.keel | diff - app.keel`.
- Recurrence: 2 (`rename-state` x2).
- Candidate form: print the first differing lines, or a unified diff, with `--check`.

### `any`, `all` and `empty?`
- Date: 2026-12-15
- Needed: "is there a completed todo" for a disabled state; the agents counted with `count` and `where` and a separate derived value instead.
- Recurrence: 2 (`todo-clear-done` x2), both knew from the docs that they are Tier 1.
- Candidate form: the Track C seed `any`, `all`, `empty?` ([../scope.md](scope.md)); this is evidence for it.

### A `rename` op, again
- Date: 2026-12-15
- Recurrence: both `rename-state` trials asked for it again (and the first eval run). The task is the same each time, so this is one task, three occurrences, not three apps.

### `before:` and `after:` need absolute paths, and the error did not say so
- Date: 2026-12-15
- Needed: `--position after:HStack[1]` (relative to the parent) failed with a bare `K0005` that listed only the top level.
- Recurrence: 1 (`done-counter` trial 2).
- Done: the error now says the path is absolute, gives an example, and lists the children of the parent.

### `fmt -w` needed the file argument
- Date: 2026-12-15
- Recurrence: 1 (`rename-state` trial 1): `K0004: file is required` although every command may leave the file out.
- Done: `fmt -w` uses the file `fmt` resolved.

### The kit leaked the task
- Date: 2026-12-15
- Found: the rename-state agent of trial 2 read `docs/pressure-log.md` in its kit, which describes its task and the missing rename op. The kit copied all of `docs/`, including the project's own process documents.
- Done: the pressure log, decisions, open questions, roadmap, growth policy and eval harness docs are no longer part of the kit. The 12 trials of this experiment used the old kit, so the rename-state result of trial 2 (and any reading of those documents in the others) is contaminated; see the limits in the run report.

## Baseline experiment, Keel arm and web arm on one model (see [../eval/run-4.md](../eval/run-4.md))
Twelve Keel and twelve plain-web trials by the same model (gpt-6 luna, as reported by the person who ran them).

### Unbalanced parentheses in a larger program
- Date: 2026-12-15
- Needed: write a 120 to 185 line Keel program (the Kanban) in one go.
- Workaround: both Kanbans needed several `write` attempts: unclosed parentheses (E0004) and columns that ended up nested because a paren was misplaced. The diagnostics, `fmt`, `outline` and `keel fix` recovered every time (7 commands, 2 failed, and 15 commands, 6 failed), once with a one-off Python edit to fix closings.
- Recurrence: 2 of 2 Kanbans by this model, 0 of 2 by the model of the first round (the two programs differ in size: 107 lines against 121 and 185).
- Candidate form: none yet. The parser already reports where an unclosed form opened and offers the fix; the cost is rounds, not impossibility. Worth watching as programs grow; a structural writer (insert node by node) avoids it.

### A rename op, once more
- Date: 2026-12-15
- Recurrence: 1 of 2 `rename-state` trials asked for it (the other used `perl`). The task is the same each time.

### The selected filter, again
- Date: 2026-12-15
- Recurrence: 1 (`kanban` trial 2 asked for a `selected`/`aria-pressed` prop on buttons). Earlier: 1. See routing.md for the `aria-current` approach.

### `write` and `fix` should show the source or a diff
- Date: 2026-12-15
- Recurrence: 2 of 12 (`counter` trial 1 wanted the canonical source after `write`; `fix-errors` trial 2 wanted a diff of what `fix` changed). The first round complained that mutations lacked an explicit "ok"; this round did not (the output was called clear), but wanted the result itself.
- Candidate form: as in "A mutation does not say plainly that the file is fine": a summary line, and the source or a diff on request.

### The smoke tool misled agents (an experiment tool defect, not a Keel finding)
- Date: 2026-12-15
- Found: deferred scripts ran before the body existed in the jsdom adapter, so the smoke tool reported null DOM references for a correct page; two web agents worked around it. Fixed, tested (`eval/test-adapter.js`), all trials verified again; the two affected Kanban trials are to be rerun.

