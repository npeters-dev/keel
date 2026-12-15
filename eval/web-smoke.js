#!/usr/bin/env node
"use strict";
// The web counterpart of `keel build` for the eval: load index.html from a
// directory in a DOM, run its scripts, and print what a script error would
// show and what is on the page, so a hand-written page can be tried without
// a browser. Usage: node web-smoke.js <dir>
const path = require("path");
const fs = require("fs");
process.env.KEEL_MODE = "web";
process.env.KEEL_SMOKE = "1";
const dir = path.resolve(process.argv[2] || ".");
if (!fs.existsSync(path.join(dir, "index.html"))) {
  console.error("no index.html in " + dir);
  process.exit(2);
}
const { load } = require("./lib/page.js");
const page = load(dir);
const name = b => b.getAttribute("aria-label") || b.textContent.trim();
console.log("title:", page.document.title);
console.log("script errors:", page.errors.length ? "\n  " + page.errors.join("\n  ") : "none");
console.log("headings:", page.all(n => /^h[1-6]$/.test(n.localName)).map(n => n.textContent.trim()).join(" | ") || "none");
console.log("buttons:", page.tag("button").map(b => JSON.stringify(name(b)) + (b.disabled ? " (disabled)" : "")).join(", ") || "none");
console.log("inputs:", page.tag("input").map(i => (i.type || "text") + ":" + JSON.stringify(i.getAttribute("aria-label") || i.getAttribute("placeholder") || i.id || "")).join(", ") || "none");
console.log("text:", page.all(n => n.children.length === 0 && n.textContent.trim() !== "").map(n => JSON.stringify(n.textContent.trim())).join(" "));
process.exit(page.errors.length ? 1 : 0);
