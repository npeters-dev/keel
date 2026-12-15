"use strict";
// Helpers that drive a Todo-like page by what is on it (button labels,
// checkbox labels, text), not by its structure, so that any correct way of
// writing the app passes.
const { load } = require("../../testdata/gen/dom/minidom.js");

function descendants(node, pred, out = []) {
  for (const c of node.children || []) {
    if (pred(c)) out.push(c);
    descendants(c, pred, out);
  }
  return out;
}

exports.open = function open(dir) {
  const page = load(dir);
  const api = {
    page,
    input: () => page.tag("input").find(i => i.getAttribute("type") === "text"),
    btn: label => page.tag("button").find(b => b.textContent === label || b.getAttribute("aria-label") === label),
    // the label of every todo, in order
    rows: () => page.tag("label").map(l => l.textContent),
    // leaf elements and their text
    texts: () => page.all(n => n.nodeType === 1 && n.children.length === 0 && n.textContent.trim() !== "").map(n => n.textContent),
    add(text) { page.type(api.input(), text); page.key(api.input(), "Enter"); },
    toggle(text) { page.check(api.box(text), !api.box(text).checked); },
    box(text) {
      const l = page.tag("label").find(x => x.textContent === text);
      if (!l) throw new Error("no todo " + JSON.stringify(text) + " among " + JSON.stringify(api.rows()));
      return descendants(l, n => n.getAttribute("type") === "checkbox")[0];
    },
    del(text) {
      let n = page.tag("label").find(x => x.textContent === text);
      for (; n; n = n.parentNode) {
        const ds = descendants(n, b => b.tagName === "button" && b.getAttribute("aria-label") === "Delete");
        if (ds.length === 1) return page.click(ds[0]);
        if (ds.length > 1) break;
      }
      throw new Error("no delete button for " + text);
    },
    filter(name) { page.click(api.btn(name)); },
  };
  return api;
};

// The behavior every Todo variant must keep.
exports.baseline = function baseline(app) {
  const assert = require("node:assert/strict");
  assert.deepEqual(app.rows(), [], "starts empty");
  assert.equal(app.btn("Add").disabled, true, "Add is disabled while the input is empty");
  for (const t of ["a", "b", "c"]) app.add(t);
  assert.deepEqual(app.rows(), ["a", "b", "c"]);
  app.toggle("b");
  app.filter("Active");
  assert.deepEqual(app.rows(), ["a", "c"], "Active filter");
  app.filter("Done");
  assert.deepEqual(app.rows(), ["b"], "Done filter");
  app.filter("All");
  assert.deepEqual(app.rows(), ["a", "b", "c"], "All filter");
  app.del("a");
  assert.deepEqual(app.rows(), ["b", "c"], "delete");
  assert.ok(app.texts().includes("1 left"), "remaining counter: " + JSON.stringify(app.texts()));
};
