#!/bin/sh
# Verify one trial: eval/verify.sh <task-id> <run-dir>
# Runs keel check, builds the page, runs the task's behavior script under
# Node, and prints the trace summary.
repo=$(cd "$(dirname "$0")/.." && pwd)
task=$1; run=$(cd "$2" && pwd)
ok=1
echo "== check"
"$run/keel-bin" check --format text --root "$run/ws" app.keel || ok=0
echo "== build"
rm -rf "$run/dist"
"$run/keel-bin" build --format text --root "$run/ws" -o "$run/dist" app.keel || ok=0
echo "== behavior"
if [ $ok = 1 ]; then node "$repo/eval/tasks/$task/verify.js" "$run/dist" "$run/ws/app.keel" || ok=0; else echo "skipped"; fi
echo "== trace"
node "$repo/eval/summarize-trace.js" "$run/trace.jsonl" "$run/commands.log"
[ $ok = 1 ] && echo "RESULT: PASS" || echo "RESULT: FAIL"
