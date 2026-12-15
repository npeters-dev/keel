"use strict";
const assert = require("node:assert/strict");
const fs = require("fs");
const todo = require("../../lib/todo.js");
if (process.env.KEEL_MODE === "web") {
  // a plain web page: every text file of the workspace
  const dir = process.argv[2];
  const files = fs.readdirSync(dir).filter(f => /\.(html|js|css)$/.test(f));
  const src = files.map(f => fs.readFileSync(dir + "/" + f, "utf8")).join("\n");
  assert.ok(!/\bdraft\b/.test(src), "`draft` still appears in " + files.filter(f => /\bdraft\b/.test(fs.readFileSync(dir + "/" + f, "utf8"))).join(", "));
  assert.ok((src.match(/\bnewTodo\b/g) || []).length >= 2, "newTodo is used");
} else {
  const src = fs.readFileSync(process.argv[3], "utf8");
  assert.ok(!/\bdraft\b/.test(src), "`draft` still appears in the source");
  assert.ok(/\(state :name newTodo\b/.test(src), "there is a state named newTodo");
  assert.equal((src.match(/\bnewTodo\b/g) || []).length, 6, "newTodo is used at every place `draft` was (declaration + 5 uses)");
}
todo.baseline(todo.open(process.argv[2]));
console.log("rename-state: behavior ok");
