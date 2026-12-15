#!/bin/sh
# Prepare one trial: eval/setup.sh <task-id> <run-dir>
# Creates <run-dir>/ws (the workspace, with the task's start files),
# <run-dir>/bin/keel (a wrapper that sets KEEL_TRACE and logs every call),
# <run-dir>/kit (a copy of docs/, and examples/counter.keel unless the task
# has a `no-examples` file), <run-dir>/prompt.md (the prompt for the agent).
set -e
task=$1; run=$2
[ -n "$task" ] && [ -n "$run" ] || { echo "usage: setup.sh <task-id> <run-dir>" >&2; exit 2; }
repo=$(cd "$(dirname "$0")/.." && pwd)
dir=$repo/eval/tasks/$task
[ -d "$dir" ] || { echo "no task $task" >&2; exit 2; }
mkdir -p "$run/ws" "$run/bin"
run=$(cd "$run" && pwd)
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
[ -e "$dir/no-examples" ] || cp "$repo/examples/counter.keel" "$run/kit/examples/"
python3 - "$repo/eval/prompt-template.md" "$dir/task.md" "$run" "$repo" > "$run/prompt.md" <<'PY'
import sys
tmpl, task, run, repo = sys.argv[1:5]  # repo is unused: the agent never sees it
s = open(tmpl).read()
for k, v in {"{{task}}": open(task).read().strip(), "{{workspace}}": run + "/ws", "{{keel}}": run + "/bin/keel", "{{kit}}": run + "/kit"}.items():
    s = s.replace(k, v)
print(s, end="")
PY
echo "$run/prompt.md"
