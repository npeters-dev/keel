#!/bin/sh
# Prepare one trial: eval/setup.sh <task-id> <run-dir> [keel|web]
#
# keel (default): the agent writes Keel and has the keel command line and a
# copy of the docs. web: the agent writes plain HTML, CSS and JavaScript and
# has node and a smoke tool that loads the page in a DOM.
#
# Creates <run-dir>/ws (the workspace, with the task's start files),
# <run-dir>/bin/keel or bin/web (a wrapper that logs every call; the keel one
# also sets KEEL_TRACE), <run-dir>/prompt.md, and for keel <run-dir>/kit (a
# copy of docs/, and examples/counter.keel unless the task has a
# `no-examples` file).
set -e
task=$1; run=$2; mode=${3:-keel}
[ -n "$task" ] && [ -n "$run" ] || { echo "usage: setup.sh <task-id> <run-dir> [keel|web]" >&2; exit 2; }
repo=$(cd "$(dirname "$0")/.." && pwd)
dir=$repo/eval/tasks/$task
[ -d "$dir" ] || { echo "no task $task" >&2; exit 2; }
mkdir -p "$run/ws" "$run/bin"
run=$(cd "$run" && pwd)

render() { # render <template> <task-file> <vars...>
python3 - "$1" "$2" "$run" "$repo" > "$run/prompt.md" <<'PY'
import sys
tmpl, task, run, repo = sys.argv[1:5]
s = open(tmpl).read()
for k, v in {"{{task}}": open(task).read().strip(), "{{workspace}}": run + "/ws", "{{keel}}": run + "/bin/keel",
             "{{web}}": run + "/bin/web", "{{kit}}": run + "/kit"}.items():
    s = s.replace(k, v)
print(s, end="")
PY
}

if [ "$mode" = web ]; then
  [ -f "$dir/task-web.md" ] || { echo "task $task has no web variant" >&2; exit 2; }
  if [ -f "$dir/web-start" ]; then cp "$repo/eval/web-start/$(cat "$dir/web-start")"/* "$run/ws/"; fi
  cat > "$run/bin/web" <<WRAP
#!/bin/sh
echo "\$ \$*" >> "$run/commands.log"
case "\$1" in
  smoke) node "$repo/eval/web-smoke.js" "\${2:-.}"; rc=\$? ;;
  *) echo "usage: web smoke [dir]" >&2; rc=2 ;;
esac
echo "exit \$rc" >> "$run/commands.log"
exit \$rc
WRAP
  chmod +x "$run/bin/web"
  render "$repo/eval/prompt-template-web.md" "$dir/task-web.md"
  echo "$run/prompt.md"
  exit 0
fi

(cd "$repo" && go build -o "$run/keel-bin" ./cmd/keel)
for f in "$dir"/start*.keel; do [ -e "$f" ] && cp "$f" "$run/ws/$(basename "$f" | sed 's/^start-//; s/^start\.keel$/app.keel/')"; done
cat > "$run/bin/keel" <<WRAP
#!/bin/sh
echo "\$ \$*" >> "$run/commands.log"
KEEL_TRACE="$run/trace.jsonl" "$run/keel-bin" "\$@"
rc=\$?
echo "exit \$rc" >> "$run/commands.log"
exit \$rc
WRAP
chmod +x "$run/bin/keel"
# The agent reads a private copy of the docs, and only the examples the task
# allows, so that it cannot find the answer in the repository.
rm -rf "$run/kit" && mkdir -p "$run/kit/examples"
cp -R "$repo/docs" "$run/kit/docs"
# The project's own process documents quote the eval tasks and what they found
# (an agent read the pressure log and found its task in it), so they are not
# part of the kit.
rm -f "$run/kit/docs/pressure-log.md" "$run/kit/docs/decisions.md" "$run/kit/docs/open-questions.md" \
      "$run/kit/docs/roadmap.md" "$run/kit/docs/eval-harness.md" "$run/kit/docs/growth-policy.md"
[ -e "$dir/no-examples" ] || cp "$repo/examples/counter.keel" "$run/kit/examples/"
render "$repo/eval/prompt-template.md" "$dir/task.md"
echo "$run/prompt.md"
