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
const s_todos = sig([]);
const s_draft = sig("");
const s_filter = sig("all");
// ---- derived ----
const d_visible = drv(() => ((m) => m === "all" ? s_todos.v : m === "active" ? s_todos.v.filter(l_t => (!l_t.done)) : s_todos.v.filter(l_t => l_t.done))(s_filter.v));
const d_remaining = drv(() => s_todos.v.filter(l_t => (!l_t.done)).length);
link(s_filter, d_visible);
link(s_todos, d_visible);
link(s_todos, d_remaining);
// ---- actions ----
function a_add_htodo() {
if ((s_draft.v.trim() !== "")) {
put(s_todos, [...s_todos.v, {id: nextId(s_todos.v), text: s_draft.v.trim(), done: false}]);
put(s_draft, "");
}
}
// ---- handlers ----
const H = [
(el) => {
a_add_htodo();
},
(el) => {
put(s_draft, el.value);
},
(el) => {
a_add_htodo();
},
(el) => {
put(s_filter, "all");
},
(el) => {
put(s_filter, "active");
},
(el) => {
put(s_filter, "done");
},
(el) => {
const row124 = rowOf(el, 124);
put(s_todos, s_todos.v.map(r => r.id === row124.item.v.id ? setIn(r, ["done"], el.checked) : r));
},
(el) => {
const row124 = rowOf(el, 124);
{ const it = rowNow(row124, s_todos, "id"); put(s_todos, s_todos.v.filter(x => x.id !== it.id)); }
},
];
// ---- view ----
const app = document.getElementById("app");
const r0 = tpl("t0");
const n0_0 = r0.childNodes[0].childNodes[1].childNodes[0];
const n0_1 = r0.childNodes[0].childNodes[1].childNodes[1];
const n0_2 = r0.childNodes[0].childNodes[3];
const n0_3 = r0.childNodes[0].childNodes[4];
bind([s_draft], () => { { const v = s_draft.v; if (n0_0.value !== v) n0_0.value = v; } });
bind([s_draft], () => { n0_1.disabled = !!(s_draft.v.trim() === ""); });
each(n0_2, [d_visible], () => get(d_visible), it => it.id, (item) => {
const row124 = { item: sig(item) };
row124.dispose = scope(() => {
const r1 = tpl("t1");
const n1_0 = r1.childNodes[0].childNodes[0].childNodes[1];
const n1_1 = r1.childNodes[0].childNodes[0].childNodes[0];
bind([row124.item], () => { n1_0.textContent = row124.item.v.text; });
bind([row124.item], () => { n1_1.checked = !!row124.item.v.done; });
row124.el = r1.childNodes[0];
});
return reg(row124, 124);
});
cond(n0_3, [d_remaining], () => ((get(d_remaining) === 0) ? 0 : 1), [
() => {
const r2 = tpl("t2");
return r2;
},
() => {
const r3 = tpl("t3");
const n3_0 = r3.childNodes[0];
bind([d_remaining], () => { n3_0.textContent = ("" + (get(d_remaining)) + " left"); });
return r3;
}
]);
app.appendChild(r0);
on(app, "change", H);
on(app, "click", H);
on(app, "input", H);
on(app, "submit", H);
})();
