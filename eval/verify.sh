#!/bin/sh
# Verify one trial: eval/verify.sh <task-id> <run-dir> [keel|web]
# keel: keel check, build, the task's behavior script under Node, the trace
# summary. web: the behavior script against the workspace (in jsdom) and the
# command log. Both print the size of what the agent wrote, as
# `SIZE files=N lines=N bytes=N`, and a final RESULT line.
repo=$(cd "$(dirname "$0")/.." && pwd)
task=$1; run=$(cd "$2" && pwd); mode=${3:-keel}
ok=1
if [ "$mode" = web ]; then
  echo "== behavior"
  KEEL_MODE=web node "$repo/eval/tasks/$task/verify.js" "$run/ws" || { ok=0
    # a second reading that ignores punctuation of the Kanban headings, to tell a wrong
    # format from wrong behavior (only the kanban script has one)
    if grep -q KEEL_LENIENT "$repo/eval/tasks/$task/verify.js" && KEEL_LENIENT=1 KEEL_MODE=web node "$repo/eval/tasks/$task/verify.js" "$run/ws" >/dev/null 2>&1; then echo "LENIENT: PASS"; fi; }
  echo "== size"
  set -- "$run"/ws/*.html "$run"/ws/*.js "$run"/ws/*.css
  files=0; for f in "$@"; do [ -f "$f" ] && files=$((files+1)); done
  echo "SIZE files=$files lines=$(cat "$@" 2>/dev/null | wc -l | tr -d ' ') bytes=$(cat "$@" 2>/dev/null | wc -c | tr -d ' ')"
  echo "== commands"
  echo "commands: $(grep -c '^\$ ' "$run/commands.log" 2>/dev/null; true), failed: $(grep -c '^exit [1-9]' "$run/commands.log" 2>/dev/null; true)"
else
  echo "== check"
  "$run/keel-bin" check --format text --root "$run/ws" app.keel || ok=0
  echo "== build"
  rm -rf "$run/dist"
  "$run/keel-bin" build --format text --root "$run/ws" -o "$run/dist" app.keel || ok=0
  echo "== behavior"
  if [ $ok = 1 ]; then node "$repo/eval/tasks/$task/verify.js" "$run/dist" "$run/ws/app.keel" || ok=0; else echo "skipped"; fi
  echo "== size"
  echo "SIZE files=1 lines=$(wc -l < "$run/ws/app.keel" | tr -d ' ') bytes=$(wc -c < "$run/ws/app.keel" | tr -d ' ')"
  echo "== trace"
  node "$repo/eval/summarize-trace.js" "$run/trace.jsonl" "$run/commands.log"
fi
[ $ok = 1 ] && echo "RESULT: PASS" || echo "RESULT: FAIL"
