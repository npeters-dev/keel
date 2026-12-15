"use strict";
// Nested loops, conditions and handlers: a handler inside an inner row
// reaches both rows, and a write goes back through the outer row.
const assert = require("node:assert/strict");
const { load } = require("./minidom.js");

const page = load(process.argv[2]);
const btn = label => page.tag("button").find(b => b.textContent === label);
const buttons = () => page.tag("button").map(b => b.textContent);
const picked = () => page.tag("p")[0].textContent;
const noTags = () => page.tag("p").filter(p => p.textContent === "no tags").length;

assert.deepEqual(page.tag("h3").map(h => h.textContent), ["work", "home"]);
assert.deepEqual(buttons(), ["work/urgent", "work/later", "add tag", "add tag"]);
assert.equal(noTags(), 1, "home has no tags yet");
assert.equal(picked(), "picked: none");

page.click(btn("work/later")); // inner row of the work row
assert.equal(picked(), "picked: 1:2");

const urgent = btn("work/urgent");
const workHeading = page.tag("h3")[0];

// push to the tags of the home row: the If switches to the loop
const addTag = page.tag("button").filter(b => b.textContent === "add tag");
page.click(addTag[1]);
assert.equal(noTags(), 0);
assert.deepEqual(buttons(), ["work/urgent", "work/later", "add tag", "home/new", "add tag"]);
page.click(btn("home/new"));
assert.equal(picked(), "picked: 2:1");

// push to the work row: the new tag gets the next id of that row's list
page.click(addTag[0]);
assert.deepEqual(buttons(), ["work/urgent", "work/later", "work/new", "add tag", "home/new", "add tag"]);
page.click(btn("work/new"));
assert.equal(picked(), "picked: 1:3");

// the other rows and the outer row keep their DOM nodes
assert.equal(btn("work/urgent"), urgent);
assert.equal(page.tag("h3")[0], workHeading);
console.log("nested ok");
