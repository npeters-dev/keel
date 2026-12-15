#!/bin/sh
# List the trials of a baseline directory that have no report.md yet, as the
# session messages to post (web first, then keel): eval/pending.sh <baseline-dir> [N]
# With N, only the first N pending. A trial counts as done once its report.md exists.
base=$(cd "$1" && pwd); limit=${2:-1000}
n=0; done_n=0; total=0
for mode in web keel; do
  for t in counter-from-scratch todo-clear-done fix-errors rename-state done-counter kanban; do
    for i in 1 2 3 4 5 6; do
      d="$base/$mode-$t-$i"; [ -d "$d" ] || continue
      total=$((total+1))
      if [ -f "$d/report.md" ]; then done_n=$((done_n+1)); continue; fi
      n=$((n+1)); [ $n -le "$limit" ] || continue
      printf '### %s %s, trial %s\n\n```\nYour instructions are in the file %s/prompt.md. Read that file and do exactly what it says. Do not read or modify anything outside the directories it names, except that when you are done you must also save the same report you reply with as the file %s/report.md. Your final message must be the report that the instructions ask for.\n```\n\n' "$mode" "$t" "$i" "$d" "$d"
    done
  done
done
echo "(done: $done_n of $total; pending: $n)"
