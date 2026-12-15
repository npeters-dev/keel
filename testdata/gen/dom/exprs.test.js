"use strict";
// Expected values are worked out by hand from the Keel semantics.
const assert = require("node:assert/strict");
const { load } = require("./minidom.js");

const page = load(process.argv[2]);
const P = page.tag("p");
const [arith, cmp, logic, shown, info, picked, chosen, same, nested, modeLabel] = P;
const btn = label => page.tag("button").find(b => b.textContent === label);
const click = label => page.click(btn(label));
const texts = () => P.map(p => p.textContent);

assert.equal(page.tag("h2")[0].textContent, "Expressions");
assert.deepEqual(texts(), [
  "8 -3 21 3 3",          // n=7: 7+1, 7-10, 7*3, div 7 2 (truncates), mod 7 4
  "true false true true", // 7<8, 7>=8, 7=7, "  hi  " != "hi"
  "false false true",     // and true false, or false false, not false
  "[hi] 7",               // trim removes the spaces
  "2 1 6",                // 2 items, 1 not done, next id is max(1,5)+1
  "A", "no",
  "true false",           // structural equality of lists
  "2",                    // (field (field cfg b) c)
  "mode a",               // an enum value is shown as its variant name
]);

click("bump"); // n = 8
assert.equal(arith.textContent, "9 -2 24 4 0");
assert.equal(cmp.textContent, "false true false true");
assert.equal(shown.textContent, "[hi] 8");

click("mode");
assert.equal(picked.textContent, "B");
assert.equal(modeLabel.textContent, "mode b");

click("flip"); // flag = true
assert.equal(logic.textContent, "true true false");
assert.equal(chosen.textContent, "yes");

click("add"); // items 1, 5, 6
assert.equal(info.textContent, "3 2 7");

click("drop"); // removes id 1 by key, whatever the other fields say
assert.equal(info.textContent, "2 1 7");

click("deep");
assert.equal(nested.textContent, "9");

click("multi"); // reads see earlier writes in the same handler: n = 1, n = 2
assert.equal(shown.textContent, "[w] 2");

const writes = info.writes || 0;
click("two"); // two pushes in one handler: ids 7 and 8, one DOM update
assert.equal(info.textContent, "4 3 9");
assert.equal((info.writes || 0) - writes, 1, "two writes to items in one handler update the DOM once");

click("branch"); // flag is true
assert.equal(shown.textContent, "[w] 100");
click("flip");
click("branch"); // flag is false
assert.equal(shown.textContent, "[w] 200");
assert.equal(logic.textContent, "false false true");

click("by-mode"); // mode is b
assert.equal(shown.textContent, "[w] 20");

// values are immutable: the state list was replaced, not changed in place
assert.equal(same.textContent, "true false");
console.log("exprs ok");
