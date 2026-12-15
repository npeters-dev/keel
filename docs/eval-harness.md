# Eval harness
> Authority: spec    Tier: 1    Status: draft

The risk: LLMs have seen almost no Keel. The thesis is that strict, uniform rules plus structured diagnostics let agents succeed anyway. The eval measures exactly that.

A tiny manual eval (five tasks, then a larger sixth) was run in Tier 0: see [../eval/README.md](../eval/README.md) for how to repeat it and [../eval/run-1.md](../eval/run-1.md) and [../eval/run-2.md](../eval/run-2.md) for the results. Its layout differs from the one below (a prompt, an optional start file and a behavior script per task, shell scripts instead of `keel-eval`); the harness below replaces it. It uses `KEEL_TRACE` ([agent-interface.md](agent-interface.md)) to record what the agent did. The full harness below is Tier 1, Track A.

## The experiment
Run the same tasks with an agent in three tool modes and compare:
- **none:** the agent gets the prompt and the generated spec text, but no `keel` binary.
- **cli:** `keel` is on the PATH.
- **mcp:** the agent has the Keel MCP server.

If structured feedback helps, success rate and turns-to-green improve from none to cli to mcp.

## Layout
```
eval/tasks/<id>/task.json     prompt, starting files, checks, tags
eval/tasks/<id>/start.keel    optional starting file
eval/results/<run-id>/        results.jsonl, per-trial traces, report.md   (not committed)
```
`task.json` holds the prompt, the files to place in the workspace, and a list of checks:
```json
{ "id": "todo-add-filter", "prompt": "...", "files": {"app.keel": "start.keel"},
  "checks": [ {"kind": "check_clean"},
              {"kind": "outline_has", "path": "state:filter"} ] }
```

## Checks
A closed set implemented in the harness, so results are comparable: `check_clean`, `outline_has`, `inspect_prop_equals`, `built_html_contains`, `file_contains`, `diagnostic_absent`. Adding a check is a deliberate change.

## Runner
```
keel-eval run --task <id|all> --agent "<command template>" --tools none|cli|mcp --trials N [--timeout 10m] [--out dir]
```
- Each trial runs in a fresh scratch workspace copied from the task.
- The harness is agent-agnostic: the agent is any command. Template variables: `{{workspace}}`, `{{prompt_file}}`, `{{keel}}` (the binary), `{{mcp_command}}` (`keel mcp --root <workspace>`), `{{spec_file}}`. Wiring the MCP server into a particular agent is the template's job.
- `KEEL_TRACE` and `KEEL_ROOT` are set for every trial. After the agent exits or times out, the harness runs the checks on the final workspace.

## Metrics
Per trial, from the op trace: success, wall time, op counts by name, diagnostic codes seen, rejected mutations, and the number of ops until the first `ok: true` (turns-to-green). Token usage is recorded only if the agent command prints a machine-readable `KEEL_USAGE {...}` line on stderr.

The report summarizes, per task and tool mode, the success rate over the trials, the median turns-to-green and the most frequent diagnostic codes. Multiple trials per cell and the agent command and version are recorded, so noise is visible.

## Initial tasks (8-10)
The mini eval already has counter, clear done, fix errors, rename state, done counter and the Kanban board (`eval/tasks`), each with a behavior script that judges the page by what is on it, so the same script can judge any implementation, including a plain HTML baseline.
Build a counter; add a filter to the todo app; fix an a11y diagnostic; rename a state variable everywhere; add a derived value and show it; refactor a duplicated handler into an action; fix a type error; change a layout (gap, padding, stack direction); add `:note`s; add a theme and switch an element's tone (needs Track B).

## Not yet
A baseline against plain HTML/CSS/JS needs a browser or DOM harness. The task format reserves a `html-baseline` kind but it is unimplemented; see [open-questions.md](open-questions.md).
