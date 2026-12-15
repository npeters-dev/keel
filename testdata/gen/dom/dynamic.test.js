"use strict";
// Dynamic regions: rows and branches that read global state must stop
// updating when they are removed, and existing rows must move (not be
// rebuilt) when the order of their keys changes.
const assert = require("node:assert/strict");
const { load } = require("./minidom.js");

const page = load(process.argv[2]);
const btn = label => page.tag("button").find(b => b.textContent === label);
const rows = () => page.all(n => n.getAttribute("data-k") === "App/VStack[0]/For[5]/Text[0]");
const rowTexts = () => rows().map(r => r.textContent);
const region = () => page.all(n => n.tagName === "p" && /^(shown|hidden)/.test(n.textContent))[0];

assert.deepEqual(rowTexts(), ["a 0", "b 0", "c 0"]);
assert.equal(region().textContent, "shown 0");

// rows and branches follow global state
page.click(btn("tick"));
assert.deepEqual(rowTexts(), ["a 1", "b 1", "c 1"]);
assert.equal(region().textContent, "shown 1");

// the order of the keys changes: the same nodes move
const [a, b, c] = rows();
page.click(btn("flip"));
assert.deepEqual(rows(), [c, b, a], "existing rows are moved, not rebuilt");
assert.deepEqual(rowTexts(), ["c 1", "b 1", "a 1"]);
page.click(btn("flip"));
assert.deepEqual(rows(), [a, b, c]);

// a removed branch is disposed: it no longer reacts to the state it read
const shown = region();
page.click(btn("swap"));
assert.equal(region().textContent, "hidden 1");
assert.notEqual(region(), shown);
const shownWrites = shown.writes || 0;
page.click(btn("tick"));
page.click(btn("tick"));
assert.equal(region().textContent, "hidden 3");
assert.equal(shown.writes || 0, shownWrites, "a removed branch's bindings are disposed");

// a removed row is disposed too, and the others keep their nodes
page.click(btn("drop b"));
assert.deepEqual(rowTexts(), ["a 3", "c 3"]);
assert.deepEqual(rows(), [a, c]);
const bWrites = b.writes || 0;
page.click(btn("tick"));
assert.deepEqual(rowTexts(), ["a 4", "c 4"]);
assert.equal(b.writes || 0, bWrites, "a removed row's bindings are disposed");
console.log("dynamic ok");
