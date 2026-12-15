"use strict";
(() => {
// ---- runtime ----
// Keel runtime. The compiler emits every dependency edge, so nothing is
// tracked at run time: signals hold values, derived values are recomputed
// on demand, writes are batched per handler and flushed once at its end.
const sig = v => ({ v, subs: new Set(), deps: new Set() });
const drv = fn => ({ fn, dirty: true, subs: new Set(), deps: new Set() });
const get = s => { if (s.fn && s.dirty) { s.v = s.fn(); s.dirty = false; } return s.v; };
const link = (src, d) => src.deps.add(d);
const pend = new Set();
const mark = s => { for (const d of s.deps) { d.dirty = true; mark(d); } for (const f of s.subs) pend.add(f); };
const flush = () => { while (pend.size) { const fs = [...pend]; pend.clear(); fs.forEach(f => f()); } };
const batch = fn => { try { fn(); } finally { flush(); } };
const put = (s, v) => { if (!Object.is(s.v, v)) { s.v = v; mark(s); } };

// Scopes own subscriptions: disposing a scope (a removed row or branch)
// unsubscribes everything bound inside it.
let owner = null;
const own = f => { if (owner) owner.push(f); };
const scope = fn => {
  const prev = owner, cs = [];
  owner = cs;
  try { fn(); } finally { owner = prev; }
  return () => { cs.forEach(f => f()); cs.length = 0; };
};
const bind = (ds, fn) => {
  ds.forEach(d => d.subs.add(fn));
  own(() => { ds.forEach(d => d.subs.delete(fn)); pend.delete(fn); });
  fn();
};

const tpl = id => document.getElementById(id).content.cloneNode(true);
const drop = n => n.parentNode && n.parentNode.removeChild(n);

// cond mounts the branch picked by pick() (-1: none) before the anchor.
const cond = (anchor, ds, pick, branches) => {
  let cur = -2, live;
  const clear = () => { if (live) { live.dispose(); live.nodes.forEach(drop); live = null; } };
  bind(ds, () => {
    const i = pick();
    if (i === cur) return;
    cur = i;
    clear();
    if (i < 0) return;
    let frag;
    const dispose = scope(() => { frag = branches[i](); });
    live = { dispose, nodes: [...frag.childNodes] };
    anchor.parentNode.insertBefore(frag, anchor);
  });
  own(clear);
};

// each keeps one row per key before the anchor. Rows are matched by key; a
// row whose item changed gets the new item, so only its bindings rerun.
const rowMap = new WeakMap();
const reg = (row, f) => { row.f = f; rowMap.set(row.el, row); return row; };
const rowOf = (el, f) => {
  for (let n = el; n; n = n.parentNode) { const r = rowMap.get(n); if (r && r.f === f) return r; }
};
const rowNow = (row, src, key) => src.v.find(x => x[key] === row.item.v[key]) || row.item.v;
const each = (anchor, ds, list, keyOf, mk) => {
  let rows = new Map();
  bind(ds, () => {
    const next = new Map(), order = [];
    for (const item of list()) {
      const k = keyOf(item);
      if (next.has(k)) throw new Error("duplicate key " + k);
      let row = rows.get(k);
      if (row) put(row.item, item); else row = mk(item);
      next.set(k, row);
      order.push(row);
    }
    rows.forEach((row, k) => { if (!next.has(k)) { row.dispose(); drop(row.el); } });
    let ref = anchor;
    for (let i = order.length - 1; i >= 0; i--) {
      const el = order[i].el;
      if (el.nextSibling !== ref) anchor.parentNode.insertBefore(el, ref);
      ref = el;
    }
    rows = next;
  });
  own(() => rows.forEach(r => r.dispose()));
};

// on attaches one delegated listener for an event type. "submit" is the
// Enter key; "input" ignores IME composition until it ends.
const on = (root, type, H) => {
  const a = "data-h-" + type;
  const run = e => {
    const el = e.target.closest("[" + a + "]");
    if (el && root.contains(el)) batch(() => H[el.getAttribute(a)](el));
  };
  if (type == "submit") root.addEventListener("keydown", e => { if (e.key == "Enter" && !e.isComposing) run(e); });
  else root.addEventListener(type, type == "input" ? e => { if (!e.isComposing) run(e); } : run);
  if (type == "input") root.addEventListener("compositionend", run);
};

const eq = (a, b) => a === b || (a && b && typeof a == "object" && typeof b == "object" &&
  Object.keys(a).length == Object.keys(b).length && Object.keys(a).every(k => eq(a[k], b[k])));
const nextId = l => l.reduce((m, x) => Math.max(m, x.id), 0) + 1;
const setIn = (o, ks, v) => ks.length ? { ...o, [ks[0]]: setIn(o[ks[0]], ks.slice(1), v) } : v;
const div = (a, b) => { if (!b) throw new RangeError("division by zero"); return Math.trunc(a / b); };
const mod = (a, b) => { if (!b) throw new RangeError("division by zero"); return a % b; };
// ---- state ----
const s_n = sig(7);
const s_s = sig("  hi  ");
const s_items = sig([{id: 1, name: "a", done: false}, {id: 5, name: "b", done: true}]);
const s_mode = sig("a");
const s_flag = sig(false);
const s_cfg = sig({a: 1, b: {c: 2}});
// ---- derived ----
const d_arith = drv(() => ("" + ((s_n.v + 1)) + " " + ((s_n.v - 10)) + " " + ((s_n.v * 3)) + " " + (div(s_n.v, 2)) + " " + (mod(s_n.v, 4))));
const d_cmp = drv(() => ("" + ((s_n.v < 8)) + " " + ((s_n.v >= 8)) + " " + ((s_n.v === 7)) + " " + ((s_s.v !== "hi"))));
const d_logic = drv(() => ("" + ((true && s_flag.v)) + " " + ((false || s_flag.v)) + " " + ((!s_flag.v))));
const d_shown = drv(() => ("[" + (s_s.v.trim()) + "] " + (s_n.v)));
const d_opens = drv(() => s_items.v.filter(l_i => (!l_i.done)));
const d_info = drv(() => ("" + (s_items.v.length) + " " + (get(d_opens).length) + " " + (nextId(s_items.v))));
const d_picked = drv(() => ((m) => m === "a" ? "A" : m === "b" ? "B" : "C")(s_mode.v));
const d_chosen = drv(() => (s_flag.v ? "yes" : "no"));
const d_same = drv(() => ("" + (eq(s_items.v, s_items.v)) + " " + (eq(s_items.v, get(d_opens)))));
const d_nested = drv(() => ("" + (s_cfg.v.b.c)));
const d_mode_hlabel = drv(() => ("mode " + (s_mode.v)));
link(s_n, d_arith);
link(s_n, d_cmp);
link(s_s, d_cmp);
link(s_flag, d_logic);
link(s_n, d_shown);
link(s_s, d_shown);
link(s_items, d_opens);
link(s_items, d_info);
link(d_opens, d_info);
link(s_mode, d_picked);
link(s_flag, d_chosen);
link(s_items, d_same);
link(d_opens, d_same);
link(s_cfg, d_nested);
link(s_mode, d_mode_hlabel);
// ---- actions ----
function a_bump() {
put(s_n, (s_n.v + 1));
}
function a_next_hmode() {
put(s_mode, "b");
}
function a_add() {
put(s_items, [...s_items.v, {id: nextId(s_items.v), name: "c", done: false}]);
}
function a_drop() {
{ const it = {id: 1, name: "x", done: true}; put(s_items, s_items.v.filter(x => x.id !== it.id)); }
}
function a_flip() {
put(s_flag, !s_flag.v);
}
function a_deep() {
put(s_cfg, setIn(s_cfg.v, ["b", "c"], 9));
}
function a_multi() {
put(s_n, 1);
put(s_n, (s_n.v + s_n.v));
if (s_flag.v) {
put(s_s, "w");
}
}
function a_two() {
a_add();
a_add();
}
function a_branch() {
if (s_flag.v) {
put(s_n, 100);
} else {
put(s_n, 200);
}
}
function a_by_hmode() {
switch (s_mode.v) {
case "a": {
put(s_n, 10);
break;
}
case "b": {
put(s_n, 20);
break;
}
case "c": {
put(s_n, 30);
break;
}
}
}
// ---- handlers ----
const H = [
(el) => {
a_bump();
},
(el) => {
a_next_hmode();
},
(el) => {
a_add();
},
(el) => {
a_drop();
},
(el) => {
a_flip();
},
(el) => {
a_deep();
},
(el) => {
a_multi();
},
(el) => {
a_two();
},
(el) => {
a_branch();
},
(el) => {
a_by_hmode();
},
];
// ---- view ----
const app = document.getElementById("app");
const r0 = tpl("t0");
const n0_0 = r0.childNodes[0].childNodes[1];
const n0_1 = r0.childNodes[0].childNodes[2];
const n0_2 = r0.childNodes[0].childNodes[3];
const n0_3 = r0.childNodes[0].childNodes[4];
const n0_4 = r0.childNodes[0].childNodes[5];
const n0_5 = r0.childNodes[0].childNodes[6];
const n0_6 = r0.childNodes[0].childNodes[7];
const n0_7 = r0.childNodes[0].childNodes[8];
const n0_8 = r0.childNodes[0].childNodes[9];
const n0_9 = r0.childNodes[0].childNodes[10];
bind([d_arith], () => { n0_0.textContent = get(d_arith); });
bind([d_cmp], () => { n0_1.textContent = get(d_cmp); });
bind([d_logic], () => { n0_2.textContent = get(d_logic); });
bind([d_shown], () => { n0_3.textContent = get(d_shown); });
bind([d_info], () => { n0_4.textContent = get(d_info); });
bind([d_picked], () => { n0_5.textContent = get(d_picked); });
bind([d_chosen], () => { n0_6.textContent = get(d_chosen); });
bind([d_same], () => { n0_7.textContent = get(d_same); });
bind([d_nested], () => { n0_8.textContent = get(d_nested); });
bind([d_mode_hlabel], () => { n0_9.textContent = get(d_mode_hlabel); });
app.appendChild(r0);
on(app, "click", H);
})();
