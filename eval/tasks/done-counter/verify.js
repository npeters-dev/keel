"use strict";
const assert = require("node:assert/strict");
const fs = require("fs");
const todo = require("../../lib/todo.js");
const app = todo.open(process.argv[2]);
const doneText = () => {
  const t = app.texts().filter(x => /^\d+ done$/.test(x));
  assert.equal(t.length, 1, "exactly one `N done` line: " + JSON.stringify(app.texts()));
  return t[0];
};
assert.equal(doneText(), "0 done");
for (const t of ["a", "b", "c"]) app.add(t);
assert.equal(doneText(), "0 done");
app.toggle("a"); app.toggle("c");
assert.equal(doneText(), "2 done");
app.filter("Active");
assert.equal(doneText(), "2 done", "the count does not depend on the filter");
app.filter("All");
app.del("a");
assert.equal(doneText(), "1 done");
app.toggle("c");
assert.equal(doneText(), "0 done");
if (process.env.KEEL_MODE !== "web") {
  const src = fs.readFileSync(process.argv[3], "utf8");
  assert.ok(/\(derived :name /.test(src.replace(/\(derived :name (visible|remaining)\b/g, "")), "a new derived value was added");
}
todo.baseline(todo.open(process.argv[2]));
console.log("done-counter: behavior ok");
