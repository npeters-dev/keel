"use strict";
const assert = require("node:assert/strict");
const { load } = require("./minidom.js");

const page = load(process.argv[2]);
const [text] = page.tag("p");
const [button] = page.tag("button");

assert.equal(text.textContent, "Count: 0", "initial render");
assert.equal(button.textContent, "Increment");
assert.equal(text.getAttribute("data-k"), "App/VStack[0]/Text[0]");
assert.match(text.className, /\bfs-5\b/);

const before = text.writes || 0;
page.click(button);
assert.equal(text.textContent, "Count: 1");
page.click(button);
page.click(button);
assert.equal(text.textContent, "Count: 3");
assert.equal((text.writes || 0) - before, 3, "one DOM write per click");

// clicking the container, not the button, does nothing
page.click(page.app.children[0]);
assert.equal(text.textContent, "Count: 3");
console.log("counter ok");
