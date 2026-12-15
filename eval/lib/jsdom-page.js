"use strict";
// A page loaded into jsdom with the same small interface as
// testdata/gen/dom/minidom.js (load, all, tag, click, type, key, check), so
// that the behavior scripts of the eval judge hand-written web pages and
// generated pages alike. It behaves like a browser where the scripts can
// tell: a click on a disabled control does nothing, a click on a checkbox
// toggles it, Enter in an input commits it and submits its form. It does not
// model layout or CSS: nothing is "visible" or "hidden".
//
// Scripts are inlined before the page is built so that loading is
// synchronous: the scripts have run when load returns, and DOMContentLoaded
// and load have been dispatched.
const fs = require("fs");
const path = require("path");
const { JSDOM, VirtualConsole } = require("jsdom");

const SKIP = new Set(["script", "style", "template", "head", "meta", "link", "title"]);

// External scripts are inlined so that loading is synchronous. A script with
// defer (or async) runs after the document is parsed in a browser, and an
// inline script would ignore the attribute and run at its place in the head,
// before the elements it needs exist: such scripts are moved to the end of the
// body, in order, which is when a browser would run them.
function inlineScripts(html, dir) {
  const deferred = [];
  html = html.replace(/<script\b([^>]*?)\bsrc=["']([^"']+)["']([^>]*)>\s*<\/script>/gi, (all, a, src, b) => {
    if (/^[a-z]+:\/\//i.test(src)) return all; // no network
    const file = path.join(dir, src.replace(/^\.\//, ""));
    if (!fs.existsSync(file)) return all;
    const code = fs.readFileSync(file, "utf8").replace(/<\/script/gi, "<\\/script");
    const attrs = (a + " " + b).replace(/\b(defer|async)\b(=["'][^"']*["'])?/gi, "").trim();
    const tag = `<script${attrs ? " " + attrs : ""}>${code}</script>`;
    if (/\b(defer|async)\b/i.test(a + " " + b)) { deferred.push(tag); return ""; }
    return tag;
  });
  if (!deferred.length) return html;
  return /<\/body>/i.test(html) ? html.replace(/<\/body>/i, deferred.join("\n") + "\n</body>") : html + deferred.join("\n");
}

function load(dir) {
  const html = inlineScripts(fs.readFileSync(path.join(dir, "index.html"), "utf8"), dir);
  const errors = [];
  const vc = new VirtualConsole();
  // the first line only: the stack is jsdom's, not the page's
  const first = s => String(s).split("\n")[0];
  vc.on("jsdomError", e => errors.push(first((e && e.detail && (e.detail.message || e.detail)) || (e && e.message) || e)));
  vc.on("error", (...a) => errors.push("console.error: " + first(a.join(" "))));
  const dom = new JSDOM(html, { runScripts: "dangerously", pretendToBeVisual: true, virtualConsole: vc, url: "http://localhost/" });
  const { window } = dom;
  const { document } = window;

  // tests compare lower-case tag names, as the fake DOM reports them
  Object.defineProperty(window.Element.prototype, "tagName", { get() { return this.localName; }, configurable: true });

  // scripts that wait for these events have run once load returns
  if (document.readyState !== "complete") {
    document.dispatchEvent(new window.Event("DOMContentLoaded", { bubbles: true }));
    window.dispatchEvent(new window.Event("load"));
  }
  process.on("exit", () => {
    if (errors.length && !process.env.KEEL_SMOKE) process.stderr.write("page errors:\n  " + errors.join("\n  ") + "\n");
    window.close();
  });

  const root = () => document.getElementById("app") || document.body;
  const committed = new WeakMap(); // last value an input committed with a change event
  const page = {
    document, window, errors,
    get app() { return root(); },
    all(pred) {
      const out = [];
      const walk = n => {
        for (const c of n.children) {
          if (SKIP.has(c.localName)) continue;
          if (pred(c)) out.push(c);
          walk(c);
        }
      };
      if (pred(root())) out.push(root());
      walk(root());
      return out;
    },
    tag(name) { return page.all(n => n.localName === name); },
    click(el) { el.click(); },
    type(el, value) {
      el.focus();
      el.value = value;
      el.dispatchEvent(new window.InputEvent("input", { bubbles: true, inputType: "insertText", data: null, isComposing: false }));
    },
    key(el, key) {
      el.focus();
      const down = new window.KeyboardEvent("keydown", { key, bubbles: true, cancelable: true, isComposing: false });
      el.dispatchEvent(down);
      if (key === "Enter" && !down.defaultPrevented && el.localName === "input") {
        if (committed.get(el) !== el.value) {
          committed.set(el, el.value);
          el.dispatchEvent(new window.Event("change", { bubbles: true }));
        }
        if (el.form) el.form.requestSubmit();
      }
      el.dispatchEvent(new window.KeyboardEvent("keyup", { key, bubbles: true, cancelable: true, isComposing: false }));
    },
    check(el, on) { if (el.checked !== on) el.click(); },
    texts(name) { return page.tag(name).map(n => n.textContent); },
  };
  return page;
}

module.exports = { load };
