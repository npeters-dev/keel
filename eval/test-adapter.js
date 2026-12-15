#!/usr/bin/env node
"use strict";
// Checks of the jsdom adapter itself (run: node eval/test-adapter.js). The
// adapter judges hand-written pages, so a mistake in it fails a good page: a
// deferred script once ran before the body existed and a correct Kanban was
// marked as failing.
process.env.KEEL_MODE = "web";
process.env.KEEL_SMOKE = "1";
const assert = require("node:assert/strict");
const fs = require("fs");
const os = require("os");
const path = require("path");
const { load } = require("./lib/page.js");

function page(files) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "adapter-"));
  for (const [name, text] of Object.entries(files)) fs.writeFileSync(path.join(dir, name), text);
  return load(dir);
}
const wire = `
  var b = document.getElementById("b"), out = document.getElementById("out");
  out.textContent = b ? "found" : "missing";
  if (b) b.addEventListener("click", function () { out.textContent = "clicked"; });`;
const body = '<button id="b">Go</button><p id="out"></p>';

// a script at the end of the body, in the head with defer, in the head without defer
let p = page({ "index.html": `<!doctype html><title>t</title><body>${body}<script src="app.js"></script></body>`, "app.js": wire });
assert.equal(p.document.getElementById("out").textContent, "found", "script at the end of the body");
p.click(p.document.getElementById("b"));
assert.equal(p.document.getElementById("out").textContent, "clicked");

p = page({ "index.html": `<!doctype html><head><script src="app.js" defer></script></head><body>${body}</body>`, "app.js": wire });
assert.equal(p.document.getElementById("out").textContent, "found", "a deferred script in the head sees the body");
p.click(p.document.getElementById("b"));
assert.equal(p.document.getElementById("out").textContent, "clicked", "and its handlers work");

p = page({ "index.html": `<!doctype html><head><script defer src="a.js"></script><script src="b.js" defer></script></head><body>${body}</body>`,
  "a.js": 'window.order = ["a"];', "b.js": 'window.order.push("b");' });
assert.deepEqual(Array.from(p.window.order), ["a", "b"], "deferred scripts keep their order");

p = page({ "index.html": `<!doctype html><head><script src="app.js"></script></head><body>${body}</body>`, "app.js": 'window.sawButton = !!document.getElementById("b");' });
assert.equal(p.window.sawButton, false, "a plain script in the head runs before the body, as in a browser");

// DOMContentLoaded handlers have run when load returns, once
p = page({ "index.html": `<!doctype html><body><p id="n"></p><script>var n = 0; document.addEventListener("DOMContentLoaded", function () { n++; document.getElementById("n").textContent = n; });</script></body>` });
assert.equal(p.document.getElementById("n").textContent, "1", "DOMContentLoaded handlers ran once");

// a disabled control does not fire; a checkbox click toggles; Enter submits a form
p = page({ "index.html": `<!doctype html><body><button id="d" disabled>x</button><input id="c" type="checkbox"><form id="f"><input id="t" type="text"></form><p id="o"></p>
<script>document.getElementById("d").addEventListener("click",function(){o.textContent="fired"});
document.getElementById("f").addEventListener("submit",function(e){e.preventDefault();o.textContent="submitted:"+t.value});</script></body>` });
p.click(p.document.getElementById("d"));
assert.equal(p.document.getElementById("o").textContent, "", "a disabled button does not fire");
p.check(p.document.getElementById("c"), true);
assert.equal(p.document.getElementById("c").checked, true);
p.type(p.document.getElementById("t"), "hi");
p.key(p.document.getElementById("t"), "Enter");
assert.equal(p.document.getElementById("o").textContent, "submitted:hi", "Enter in a form input submits the form");
console.log("adapter ok");
