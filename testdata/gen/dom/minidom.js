// A tiny DOM for testing generated Keel pages in Node without dependencies.
// It parses the markup the compiler produces (well-formed, no whitespace
// between elements), supports <template>, event bubbling, closest() for
// [attribute] selectors, and counts text and attribute writes so tests can
// check that updates are batched.
"use strict";
const fs = require("fs");
const path = require("path");

class Node {
  constructor(nodeType) { this.nodeType = nodeType; this.parentNode = null; this.childNodes = []; }
  get firstChild() { return this.childNodes[0] || null; }
  get nextSibling() {
    if (!this.parentNode) return null;
    const sibs = this.parentNode.childNodes;
    return sibs[sibs.indexOf(this) + 1] || null;
  }
  get children() { return this.childNodes.filter(n => n.nodeType === 1); }
  appendChild(child) { return this.insertBefore(child, null); }
  insertBefore(child, ref) {
    if (child.nodeType === 11) { [...child.childNodes].forEach(c => this.insertBefore(c, ref)); return child; }
    if (child.parentNode) child.parentNode.removeChild(child);
    const i = ref ? this.childNodes.indexOf(ref) : this.childNodes.length;
    this.childNodes.splice(i, 0, child);
    child.parentNode = this;
    return child;
  }
  removeChild(child) {
    const i = this.childNodes.indexOf(child);
    if (i < 0) throw new Error("removeChild: not a child");
    this.childNodes.splice(i, 1);
    child.parentNode = null;
    return child;
  }
  contains(n) { for (let c = n; c; c = c.parentNode) if (c === this) return true; return false; }
  get textContent() { return this.childNodes.map(c => c.textContent).join(""); }
  set textContent(v) {
    this.writes = (this.writes || 0) + 1;
    this.childNodes.forEach(c => c.parentNode = null);
    this.childNodes = [];
    if (v !== "") this.appendChild(new Text(String(v)));
  }
}
class Text extends Node {
  constructor(data) { super(3); this.data = data; }
  get textContent() { return this.data; }
  set textContent(v) { this.data = String(v); }
  cloneNode() { return new Text(this.data); }
}
class Comment extends Node {
  constructor(data) { super(8); this.data = data; }
  get textContent() { return ""; }
  cloneNode() { return new Comment(this.data); }
}
class Fragment extends Node {
  constructor() { super(11); }
  cloneNode(deep) { const f = new Fragment(); if (deep) this.childNodes.forEach(c => f.appendChild(c.cloneNode(true))); return f; }
}
class Element extends Node {
  constructor(tag) {
    super(1); this.tagName = tag.toLowerCase(); this.attrs = new Map(); this.listeners = {};
    if (this.tagName === "template") this.content = new Fragment();
  }
  getAttribute(n) { return this.attrs.has(n) ? this.attrs.get(n) : null; }
  setAttribute(n, v) { this.attrs.set(n, String(v)); }
  removeAttribute(n) { this.attrs.delete(n); }
  hasAttribute(n) { return this.attrs.has(n); }
  get id() { return this.getAttribute("id") || ""; }
  get className() { return this.getAttribute("class") || ""; }
  set className(v) { this.setAttribute("class", v); }
  get disabled() { return this.attrs.has("disabled"); }
  set disabled(v) { this.writes = (this.writes || 0) + 1; v ? this.setAttribute("disabled", "") : this.removeAttribute("disabled"); }
  get checked() { return !!this._checked; }
  set checked(v) { this._checked = !!v; }
  get value() { return this._value || ""; }
  set value(v) { this.valueWrites = (this.valueWrites || 0) + 1; this._value = String(v); }
  closest(sel) {
    const m = /^\[([^\]=]+)\]$/.exec(sel);
    if (!m) throw new Error("unsupported selector " + sel);
    for (let n = this; n; n = n.parentNode) if (n.nodeType === 1 && n.attrs.has(m[1])) return n;
    return null;
  }
  addEventListener(type, fn) { (this.listeners[type] = this.listeners[type] || []).push(fn); }
  dispatchEvent(ev) {
    ev.target = this;
    for (let n = this; n; n = n.parentNode) {
      for (const fn of (n.listeners && n.listeners[ev.type]) || []) fn(ev);
      if (ev.cancelBubble) break;
    }
    return true;
  }
  cloneNode(deep) {
    const e = new Element(this.tagName);
    this.attrs.forEach((v, k) => e.attrs.set(k, v));
    if (deep) {
      if (this.content) e.content = this.content.cloneNode(true);
      this.childNodes.forEach(c => e.appendChild(c.cloneNode(true)));
    }
    return e;
  }
}

const VOID = new Set(["meta", "link", "input", "br", "img"]);
const unescape = s => s.replace(/&lt;/g, "<").replace(/&gt;/g, ">").replace(/&quot;/g, '"').replace(/&#39;/g, "'").replace(/&amp;/g, "&");

function parse(html) {
  const doc = new Fragment();
  const stack = [doc];
  const box = n => (n.tagName === "template" ? n.content : n);
  const re = /<!--([\s\S]*?)-->|<!doctype[^>]*>|<\/([a-zA-Z0-9]+)>|<([a-zA-Z][a-zA-Z0-9]*)((?:\s+[^\s=>\/]+(?:="[^"]*")?)*)\s*(\/?)>|([^<]+)/gi;
  let m;
  while ((m = re.exec(html))) {
    const top = box(stack[stack.length - 1]);
    if (m[1] !== undefined) top.appendChild(new Comment(m[1]));
    else if (m[2]) stack.pop();
    else if (m[3]) {
      const el = new Element(m[3]);
      for (const a of m[4].matchAll(/([^\s=>]+)(?:="([^"]*)")?/g)) el.attrs.set(a[1], a[2] === undefined ? "" : unescape(a[2]));
      top.appendChild(el);
      if (!VOID.has(el.tagName) && !m[5]) stack.push(el);
    } else if (m[6] !== undefined) top.appendChild(new Text(unescape(m[6])));
  }
  return doc;
}

function walk(node, fn) {
  fn(node);
  if (node.content) walk(node.content, fn);
  node.childNodes.forEach(c => walk(c, fn));
}

// load reads index.html and app.js from a directory, runs the script
// against the parsed page and returns helpers for tests.
function load(dir) {
  const tree = parse(fs.readFileSync(path.join(dir, "index.html"), "utf8"));
  const document = {
    getElementById(id) { let found = null; walk(tree, n => { if (!found && n.nodeType === 1 && n.id === id) found = n; }); return found; },
  };
  new Function("document", fs.readFileSync(path.join(dir, "app.js"), "utf8"))(document);
  const page = {
    document,
    tree,
    app: document.getElementById("app"),
    all(pred) { const out = []; walk(page.app, n => { if (n.nodeType === 1 && pred(n)) out.push(n); }); return out; },
    tag(name) { return page.all(n => n.tagName === name); },
    click(el) { el.dispatchEvent({ type: "click", bubbles: true }); },
    // type into an input: the browser has already changed the value when
    // the input event fires
    type(el, value) { el._value = value; el.dispatchEvent({ type: "input", bubbles: true, isComposing: false }); },
    key(el, key) { el.dispatchEvent({ type: "keydown", bubbles: true, key, isComposing: false }); },
    check(el, on) { el.checked = on; el.dispatchEvent({ type: "change", bubbles: true }); },
    texts(name) { return page.tag(name).map(n => n.textContent); },
  };
  return page;
}

module.exports = { load, parse, Element, Text, Comment, Fragment };
