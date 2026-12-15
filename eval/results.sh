#!/bin/sh
# Tabulate the trials of a baseline directory: eval/results.sh <baseline-dir>
# Runs verify.sh for every <mode>-<task>-<n> directory (mode keel or web) and
# prints one markdown row per trial: result, size of what the agent wrote,
# commands run and failed.
repo=$(cd "$(dirname "$0")/.." && pwd)
base=$(cd "$1" && pwd)
echo "| trial | result | lines | bytes | commands (failed) | note |"
echo "|---|---|---|---|---|---|"
for d in "$base"/keel-* "$base"/web-*; do
  [ -d "$d" ] || continue
  name=$(basename "$d"); mode=${name%%-*}; rest=${name#*-}; task=${rest%-*}
  out=$("$repo/eval/verify.sh" "$task" "$d" "$mode" 2>&1)
  res=$(echo "$out" | sed -n 's/^RESULT: //p')
  echo "$out" | grep -q "^LENIENT: PASS" && res="$res (lenient: PASS)"
  size=$(echo "$out" | sed -n 's/^SIZE files=[0-9]* lines=\([0-9]*\) bytes=\([0-9]*\)$/\1 | \2/p')
  if [ "$mode" = web ]; then cmds=$(echo "$out" | sed -n 's/^commands: \([0-9]*\), failed: \([0-9]*\)$/\1 (\2)/p')
  else
    n=$(grep -c '^\$ ' "$d/commands.log" 2>/dev/null); f=$(grep -c '^exit [1-9]' "$d/commands.log" 2>/dev/null)
    cmds="${n:-0} (${f:-0})"
  fi
  note=""; [ -f "$d/NOTE" ] && note=$(tr '\n' ' ' < "$d/NOTE")
  echo "| $name | ${res:-?} | ${size:-- | -} | ${cmds:-?} | $note |"
done
