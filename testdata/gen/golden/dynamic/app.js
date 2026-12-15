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
const s_tick = sig(0);
const s_rev = sig(false);
const s_on = sig(true);
const s_fwd = sig([{id: 1, name: "a"}, {id: 2, name: "b"}, {id: 3, name: "c"}]);
const s_back = sig([{id: 3, name: "c"}, {id: 2, name: "b"}, {id: 1, name: "a"}]);
// ---- derived ----
const d_order = drv(() => (s_rev.v ? s_back.v : s_fwd.v));
link(s_back, d_order);
link(s_fwd, d_order);
link(s_rev, d_order);
// ---- actions ----
function a_bump() {
put(s_tick, (s_tick.v + 1));
}
function a_flip() {
put(s_rev, !s_rev.v);
}
function a_swap() {
put(s_on, !s_on.v);
}
function a_drop_hb() {
put(s_fwd, s_fwd.v.filter(l_i => (l_i.id !== 2)));
put(s_back, s_back.v.filter(l_i => (l_i.id !== 2)));
}
// ---- handlers ----
const H = [
(el) => {
a_bump();
},
(el) => {
a_flip();
},
(el) => {
a_swap();
},
(el) => {
a_drop_hb();
},
];
// ---- view ----
const app = document.getElementById("app");
const r0 = tpl("t0");
const n0_0 = r0.childNodes[0].childNodes[4];
const n0_1 = r0.childNodes[0].childNodes[5];
cond(n0_0, [s_on], () => (s_on.v ? 0 : 1), [
() => {
const r1 = tpl("t1");
const n1_0 = r1.childNodes[0];
bind([s_tick], () => { n1_0.textContent = ("shown " + (s_tick.v)); });
return r1;
},
() => {
const r2 = tpl("t2");
const n2_0 = r2.childNodes[0];
bind([s_tick], () => { n2_0.textContent = ("hidden " + (s_tick.v)); });
return r2;
}
]);
each(n0_1, [d_order], () => get(d_order), it => it.id, (item) => {
const row119 = { item: sig(item) };
row119.dispose = scope(() => {
const r3 = tpl("t3");
const n3_0 = r3.childNodes[0];
bind([s_tick, row119.item], () => { n3_0.textContent = ("" + (row119.item.v.name) + " " + (s_tick.v)); });
row119.el = r3.childNodes[0];
});
return reg(row119, 119);
});
app.appendChild(r0);
on(app, "click", H);
})();
