# Baseline experiment (run 4): Keel against plain HTML, CSS and JavaScript, same model

The question: does Keel help an agent, compared with plain web code? Six tasks, two modes, two fresh sessions per cell, the same behavior scripts for both modes. **Both arms were run by the same model, "gpt-6 luna" as reported by the person who ran the sessions** (I cannot verify the model name), in fresh sessions with a prompt that pointed at a `prompt.md`; the agents saved their own reports. Date: 2026-12-15. The earlier Keel-only trials by this repository's own subagents are in [run-3.md](run-3.md).

**Status: complete.** Two web Kanban trials (1 and 2) ran with a defective tool (below) and were rerun as trials 3 and 4 with the fixed tool; both reruns pass. The table shows the reruns as the web Kanban result and keeps the first two, marked.

## What was found
Verified by [verify.sh](verify.sh) against the artifacts, not from the reports.

| task | Keel (2 trials) | plain web (2 trials) |
|---|---|---|
| counter-from-scratch | pass, pass | pass, pass |
| todo-clear-done | pass, pass | pass, pass |
| fix-errors | pass, pass | pass, pass |
| rename-state | pass, pass | pass, pass |
| done-counter | pass, pass | **fail, fail** |
| kanban | pass, pass | pass, pass (reruns 3 and 4, fixed tool) |
| **total** | **12 of 12** | **10 of 12** |
| *Kanban trials 1 and 2, defective tool* | | *pass; fail strictly (lenient: pass)* |

Counting all 14 web trials, including the two that ran with the defective tool, the web arm passed 11 of 14.

Size of what the agent ended with, in lines and bytes of source. Keel is one `.keel` file. Plain web is HTML and JavaScript, plus a CSS file that the agents chose to write (the tasks asked for no styling; Keel has built-in styling, and its source includes the style props the agents wrote), so the web column is given with and without the CSS file:

| task | Keel | plain web, HTML + JS | plain web, with CSS file |
|---|---|---|---|
| start state: the Todo | 36 lines, 1,532 B | 135 lines, 3,530 B | 202 lines, 4,370 B |
| counter-from-scratch | 10 and 10 lines, 364 B | 132 and 61 lines, 2.7 and 1.4 KB (one file, CSS inline) | same |
| todo-clear-done (the feature) | 41 lines (+5) | 148 lines (+13, in five places of two files) | 215 lines |
| done-counter | 38 lines (+2) | 135 lines (the line was replaced, see below) | 202 lines |
| kanban | 121 and 185 lines, 5.3 and 8.2 KB | 217, 246, 193 and 175 lines, 7.8, 10.0, 8.0 and 6.5 KB | 256 to 317 lines, 11.5 to 14.5 KB |

By lines Keel is about 3.6 times shorter on the Todo tasks (36 to 41 against 135 to 148, HTML and JavaScript only), 6 to 13 times shorter on the counter, and only about 1 to 2 times shorter on the Kanban (121 to 185 against 175 to 246). **By bytes the Kanban is nearly even:** the larger Keel Kanban (8.2 KB) is bigger than the smallest web one (6.5 KB). The size advantage is large for small programs and small for the biggest one here.

## The three failures, and what they are
- **`done-counter`, both web trials: a regression.** Both agents *replaced* the existing `N left` / `All done` line with `N done` and moved the list, so the old behavior was gone, although the task said everything else must keep working. The new feature itself passed the script. Both Keel agents (and all four earlier Keel agents) added a new `Text` node instead and kept the old one. In the web page the natural change is to reuse the existing counter element and its render code, in Keel the natural change is to insert a node. That is a hypothesis about the cause, not a result; it is also true that the two web failures are the same mistake by the same model, so they are not independent.
- **`web-kanban-2`, strict failure: a presentation deviation.** The column headings read `Todo 1` (a count badge) where the task says exactly `Todo (1)`. Every behavior is correct when that is ignored (`KEEL_LENIENT=1`). The Keel agents followed the exact text.
- **The tool was defective during both web Kanban trials** (the next section), so these two trials are not clean.

## Something I got wrong: the smoke tool
The web agents had `bin/web smoke`, which loads their page in jsdom. My adapter inlined external scripts so that loading is synchronous, and an inline script ignores `defer`: a page with `<script src="app.js" defer>` in its head ran the script before the body existed. The tool then reported null DOM references for a correct page. **Both web Kanban agents reported exactly that**, and worked around it (one moved its script to the end of the body, the other made its initialization null-safe and duplicated the initial markup). The verifier had the same flaw, so `web-kanban-2` was first marked as failing for a wrong reason. Fixed: deferred scripts now run after parsing, in order; `eval/test-adapter.js` tests the adapter (and fails if the fix is removed); all 24 trials were verified again with the fixed adapter (the only change was that the failure of `web-kanban-2` moved from a false one to the real heading deviation). The two reruns will tell whether the Kanban results change with a correct tool.

## What the reports say
Both arms: no agent had real difficulty with the task. Counted over the 26 reports:
- **Behavior testing.** Web agents had the smoke tool and wanted it to click (12 of the 14 web reports; the two that did not ask were the two renames); about seven wrote their own interaction check or small DOM mock, which cost effort ("needed a mock DOM"). Keel agents never ran the page (0 of 12 here, 0 of 12 before) and two asked for a headless run. Neither arm had a tool that clicks.
- **Keel: unbalanced parentheses in the larger programs.** Both Kanbans needed several attempts because of unclosed or misplaced parentheses (7 commands, 2 failed, and 15 commands, 6 failed); the diagnostics, `fmt` and `keel fix` recovered every time. The earlier Kanbans by another model had none of this.
- **Keel: repeated code per column.** Both Kanbans repeated the card controls once per column (the earlier ones avoided it by looping over a state list of columns). Both name the missing pieces: components, a row-scoped action, and a selected/pressed prop for the filter button.
- **Keel: the `fix` op worked.** Both `fix-errors` agents ran `keel fix` and were done; one noted the "skipped" note made it unsure whether more errors would appear, and asked for a diff.
- **Self-reports are soft evidence.** One web report said "ws/index.html already contained the counter, so no code changes were needed" for a workspace that was empty when the trial began: the file had been written by that same session a minute earlier (the user ran it once). Findings here come from artifacts and logs.

## Limits (read before quoting any number)
- Two trials per cell, one model, six small tasks; the two `done-counter` failures are one mistake repeated. This is nowhere near a statistical result.
- The tasks and their wording were written by the person who built Keel, with the Keel semantics in mind; the verifier's "everything else must keep working" is strict.
- The web start app was written by an agent from a behavior spec and is tidy; real pages are messier, which would favor Keel more, not less.
- The Keel agents had documentation written for them and a checker; the web agents had a loader that clicks nothing. The arms differ in tooling as well as in language. Web is also the language models know best, and Keel is new to them.
- The first two web Kanban trials ran with a defective tool and were rerun; the reruns are the ones counted in the main table, and the reruns passed with 1 and 2 commands logged and no workarounds, which is what a working tool should give.
- The sessions were run by a person on another system; I verified only what was on disk. Timestamps and command logs were used where reports and artifacts disagreed.
- Nobody blinded the verifier to the arm.

## Reading
Within these limits: with the same model, agents given Keel and its tools completed all six tasks (12 of 12), and agents using plain web code completed 10 of 12 (11 of 14 counting the two trials that ran with the defective tool). Keel source was much shorter for small programs (about 3.6 to 13 times by lines) and only modestly shorter for the Kanban (about 1 to 2 times by lines, nearly equal by bytes). The web failures are a regression when changing existing imperative code (the two `done-counter` trials; the Kanban deviation of trial 2 did not recur in the two reruns, so it may be chance or tool-related); they are the kind of error a structured edit and a checker tend to prevent, but this experiment does not show that: both Keel agents that made additions would plausibly have done so in a web page too. What it does show is that the tooling works for an agent from a different model than the one that wrote the compiler, and that Keel's remaining costs are parenthesis errors in larger programs, repetition, and having no way to try behavior.
