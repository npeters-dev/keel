#!/usr/bin/env node
"use strict";
// Summarizes an op trace (KEEL_TRACE) and the wrapper's command log of one
// trial: op counts, diagnostic codes seen, rejected mutations, op errors,
// ops until the first clean result, edits made outside keel, and commands
// that failed before reaching an op (usage errors).
const fs = require("fs");
const [tracePath, cmdsPath] = process.argv.slice(2);
const read = p => (p && fs.existsSync(p) ? fs.readFileSync(p, "utf8").trim().split("\n").filter(Boolean) : []);
const lines = read(tracePath).map(l => JSON.parse(l));
const mutating = new Set(["patch", "insert", "remove", "move", "write"]);
const count = (xs) => xs.reduce((m, x) => ((m[x] = (m[x] || 0) + 1), m), {});

const out = { ops: lines.length, byOp: count(lines.map(l => l.op)) };
out.codes = count(lines.flatMap(l => l.codes || []));
out.errors = count(lines.filter(l => l.errorCode).map(l => l.errorCode));
out.rejectedMutations = lines.filter(l => mutating.has(l.op) && !l.errorCode && !l.ok).length;
out.dryRuns = 0; // the trace does not record dryRun; see commands.dryRuns
const firstGreen = lines.findIndex(l => !l.errorCode && l.ok && (l.op === "check" || (mutating.has(l.op) && l.applied)));
out.opsToFirstGreen = firstGreen < 0 ? null : firstGreen + 1;

let last = {}, external = 0;
for (const l of lines) {
  if (l.file && l.hashBefore && last[l.file] && last[l.file] !== l.hashBefore) external++;
  if (l.file) last[l.file] = l.hashAfter || l.hashBefore || last[l.file];
}
out.editsOutsideKeel = external;

const cmds = read(cmdsPath);
const invocations = cmds.filter(l => l.startsWith("$ "));
const exits = cmds.filter(l => l.startsWith("exit "));
out.commands = {
  total: invocations.length,
  usageErrorsOrOpErrors: exits.filter(l => l === "exit 2").length,
  dryRuns: invocations.filter(l => l.includes("--dry-run")).length,
  byCommand: count(invocations.map(l => l.split(" ")[1])),
};
console.log(JSON.stringify(out, null, 2));
