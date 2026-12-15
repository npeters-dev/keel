"use strict";
// The Todo app, driven through the fake DOM. Expectations come from the
// Keel semantics, not from the generated code.
const assert = require("node:assert/strict");
const { load } = require("./minidom.js");

const page = load(process.argv[2]);
const input = page.tag("input").find(i => i.getAttribute("type") === "text");
const btn = label => page.tag("button").find(b => b.textContent === label);
const rows = () => page.all(n => n.getAttribute("data-k") === "App/VStack[0]/For[3]/HStack[0]");
const labels = () => rows().map(r => r.children[0].children[1].textContent);
const boxOf = row => row.children[0].children[0];
const delOf = row => row.children[1];
const status = () => page.all(n => n.tagName === "p" && n.getAttribute("data-k").startsWith("App/VStack[0]/If[4]"))[0];

// ---- initial page
assert.equal(page.tag("h1")[0].textContent, "Todos");
assert.equal(input.getAttribute("aria-label"), "New todo");
assert.equal(input.value, "");
assert.equal(btn("Add").disabled, true, "nothing to add yet");
assert.deepEqual(labels(), []);
assert.equal(status().textContent, "All done");

// ---- typing enables Add; the input keeps the cursor (no value write)
page.type(input, "buy milk");
assert.equal(btn("Add").disabled, false);
assert.equal(input.valueWrites || 0, 0, "the value is written only when it differs from what was typed");

// ---- Enter adds the todo and clears the draft
page.key(input, "Enter");
assert.deepEqual(labels(), ["buy milk"]);
assert.equal(input.value, "");
assert.equal(input.valueWrites, 1);
assert.equal(btn("Add").disabled, true);
assert.equal(status().textContent, "1 left");
assert.equal(boxOf(rows()[0]).checked, false);

// ---- a blank draft adds nothing, by key or by button
page.type(input, "   ");
assert.equal(btn("Add").disabled, true);
page.key(input, "Enter");
assert.deepEqual(labels(), ["buy milk"]);

// ---- IME: the draft changes only when the composition ends
page.type(input, "walk");
assert.equal(btn("Add").disabled, false);
input._value = ""; // an intermediate state of the composition
input.dispatchEvent({ type: "input", bubbles: true, isComposing: true });
assert.equal(btn("Add").disabled, false, "input during composition is ignored: the draft is still walk");
input.dispatchEvent({ type: "keydown", bubbles: true, key: "Enter", isComposing: true });
assert.deepEqual(labels(), ["buy milk"], "Enter during composition does not submit");
input._value = "walk dog";
input.dispatchEvent({ type: "compositionend", bubbles: true });
assert.equal(btn("Add").disabled, false, "composition ended: the draft is the composed text");

// ---- the button adds too
page.click(btn("Add"));
assert.deepEqual(labels(), ["buy milk", "walk dog"]);
assert.equal(status().textContent, "2 left");
const [milk, dog] = rows();
const milkText = milk.children[0].children[1];

// ---- toggling writes back by key and keeps the DOM nodes of every row
const dogText = dog.children[0].children[1];
const dogWrites = dogText.writes || 0;
const leftWrites = status().writes || 0;
page.check(boxOf(milk), true);
assert.equal(boxOf(milk).checked, true);
assert.equal(boxOf(dog).checked, false);
assert.equal(status().textContent, "1 left");
assert.equal((status().writes || 0) - leftWrites, 1, "one update per handler");
assert.deepEqual(rows(), [milk, dog], "rows are the same nodes");
assert.equal(dogText.writes || 0, dogWrites, "a row whose data did not change is not touched");
page.check(boxOf(milk), false); // and back: the written value follows the checkbox
assert.equal(boxOf(milk).checked, false);
assert.equal(status().textContent, "2 left");
page.check(boxOf(milk), true);
assert.equal(status().textContent, "1 left");

// ---- filters: matching rows keep their nodes, the others come and go
page.click(btn("Active"));
assert.deepEqual(labels(), ["walk dog"]);
assert.equal(rows()[0], dog, "the row that stays is the same node");
page.click(btn("Done"));
assert.deepEqual(labels(), ["buy milk"]);
assert.equal(boxOf(rows()[0]).checked, true, "a recreated row shows the stored state");
const milk2 = rows()[0];
assert.notEqual(milk2, milk, "a row that left was removed and a new one is built");
page.click(btn("All"));
assert.deepEqual(labels(), ["buy milk", "walk dog"], "order follows the list, not the order of creation");
assert.equal(rows()[1] instanceof Object && rows()[0], milk2);

// ---- removed rows stop updating
const gone = milk2.children[0].children[1];
const goneWrites = gone.writes || 0;
page.click(delOf(rows()[0]));
assert.deepEqual(labels(), ["walk dog"]);
assert.equal(status().textContent, "1 left");
page.type(input, "later");
page.click(btn("Add"));
page.click(btn("Active"));
assert.equal(gone.writes || 0, goneWrites, "a removed row's bindings are disposed");

// ---- delete the rest: the empty state returns
page.click(btn("All"));
while (rows().length) page.click(delOf(rows()[0]));
assert.deepEqual(labels(), []);
assert.equal(status().textContent, "All done");

// ---- the delete button is an icon with an accessible name
page.type(input, "icon");
page.key(input, "Enter");
const del = delOf(rows()[0]);
assert.equal(del.getAttribute("aria-label"), "Delete");
assert.equal(del.children[0].tagName, "svg");
assert.equal(del.children[0].children[0].tagName, "path");
console.log("todo ok");
