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
const s_cards = sig([{id: 1, title: "Write docs", status: "todo", priority: "normal"}, {id: 2, title: "Fix bug", status: "doing", priority: "high"}, {id: 3, title: "Release", status: "done", priority: "low"}]);
const s_columns = sig([{name: "Todo", status: "todo"}, {name: "Doing", status: "doing"}, {name: "Done", status: "done"}]);
const s_draft = sig("");
const s_filter = sig("all");
const s_doing_hlimit = sig(3);
// ---- derived ----
const d_shown = drv(() => s_cards.v.filter(l_c => ((s_filter.v === "all") || (l_c.priority === "high"))));
const d_doing_hcount = drv(() => s_cards.v.filter(l_c => (l_c.status === "doing")).length);
const d_done_hcount = drv(() => s_cards.v.filter(l_c => (l_c.status === "done")).length);
const d_total = drv(() => s_cards.v.length);
const d_percent_hdone = drv(() => ((get(d_total) === 0) ? 0 : div((get(d_done_hcount) * 100), get(d_total))));
const d_doing_hfull = drv(() => (get(d_doing_hcount) >= s_doing_hlimit.v));
link(s_cards, d_shown);
link(s_filter, d_shown);
link(s_cards, d_doing_hcount);
link(s_cards, d_done_hcount);
link(s_cards, d_total);
link(d_done_hcount, d_percent_hdone);
link(d_total, d_percent_hdone);
link(d_doing_hcount, d_doing_hfull);
link(s_doing_hlimit, d_doing_hfull);
// ---- actions ----
function a_add_hcard() {
if ((s_draft.v.trim() !== "")) {
put(s_cards, [...s_cards.v, {id: nextId(s_cards.v), title: s_draft.v.trim(), status: "todo", priority: "normal"}]);
put(s_draft, "");
}
}
// ---- handlers ----
const H = [
(el) => {
a_add_hcard();
},
(el) => {
put(s_draft, el.value);
},
(el) => {
a_add_hcard();
},
(el) => {
put(s_filter, "all");
},
(el) => {
put(s_filter, "high");
},
(el) => {
const row266 = rowOf(el, 266);
put(s_cards, s_cards.v.map(r => r.id === row266.item.v.id ? setIn(r, ["title"], el.value) : r));
},
(el) => {
const row266 = rowOf(el, 266);
put(s_cards, s_cards.v.map(r => r.id === row266.item.v.id ? setIn(r, ["priority"], ((m) => m === "low" ? "normal" : m === "normal" ? "high" : "low")(rowNow(row266, s_cards, "id").priority)) : r));
},
(el) => {
const row266 = rowOf(el, 266);
put(s_cards, s_cards.v.map(r => r.id === row266.item.v.id ? setIn(r, ["status"], ((m) => m === "todo" ? "todo" : m === "doing" ? "todo" : "doing")(rowNow(row266, s_cards, "id").status)) : r));
},
(el) => {
const row266 = rowOf(el, 266);
put(s_cards, s_cards.v.map(r => r.id === row266.item.v.id ? setIn(r, ["status"], ((m) => m === "todo" ? "doing" : m === "doing" ? "done" : "done")(rowNow(row266, s_cards, "id").status)) : r));
},
(el) => {
const row266 = rowOf(el, 266);
{ const it = rowNow(row266, s_cards, "id"); put(s_cards, s_cards.v.filter(x => x.id !== it.id)); }
},
];
// ---- view ----
const app = document.getElementById("app");
const r0 = tpl("t0");
const n0_0 = r0.childNodes[0].childNodes[1].childNodes[0];
const n0_1 = r0.childNodes[0].childNodes[1].childNodes[1];
const n0_2 = r0.childNodes[0].childNodes[3];
const n0_3 = r0.childNodes[0].childNodes[4].childNodes[0];
const n0_4 = r0.childNodes[0].childNodes[5];
bind([s_draft], () => { { const v = s_draft.v; if (n0_0.value !== v) n0_0.value = v; } });
bind([s_draft], () => { n0_1.disabled = !!(s_draft.v.trim() === ""); });
cond(n0_2, [d_doing_hfull], () => (get(d_doing_hfull) ? 0 : -1), [
() => {
const r1 = tpl("t1");
const n1_0 = r1.childNodes[0];
bind([d_doing_hcount, s_doing_hlimit], () => { n1_0.textContent = ("Doing is full (" + (get(d_doing_hcount)) + "/" + (s_doing_hlimit.v) + ")"); });
return r1;
}
]);
each(n0_3, [s_columns], () => s_columns.v, it => it.name, (item) => {
const row221 = { item: sig(item) };
row221.dispose = scope(() => {
const r2 = tpl("t2");
const n2_0 = r2.childNodes[0].childNodes[0];
const n2_1 = r2.childNodes[0].childNodes[1];
const n2_2 = r2.childNodes[0].childNodes[2];
bind([d_shown, row221.item], () => { n2_0.textContent = ("" + (row221.item.v.name) + " (" + (get(d_shown).filter(l_c => (l_c.status === row221.item.v.status)).length) + ")"); });
cond(n2_1, [d_shown, row221.item], () => ((get(d_shown).filter(l_c => (l_c.status === row221.item.v.status)).length === 0) ? 0 : -1), [
() => {
const r3 = tpl("t3");
return r3;
}
]);
each(n2_2, [d_shown, row221.item], () => get(d_shown).filter(l_c => (l_c.status === row221.item.v.status)), it => it.id, (item) => {
const row266 = { item: sig(item) };
row266.dispose = scope(() => {
const r4 = tpl("t4");
const n4_0 = r4.childNodes[0].childNodes[0];
const n4_1 = r4.childNodes[0].childNodes[1];
const n4_2 = r4.childNodes[0].childNodes[2].childNodes[0];
const n4_3 = r4.childNodes[0].childNodes[2].childNodes[1];
bind([row266.item], () => { { const v = row266.item.v.title; if (n4_0.value !== v) n4_0.value = v; } });
bind([row266.item], () => { n4_1.textContent = ((m) => m === "low" ? "Priority: low" : m === "normal" ? "Priority: normal" : "Priority: high")(row266.item.v.priority); });
bind([d_doing_hfull, row266.item], () => { n4_2.disabled = !!((m) => m === "todo" ? true : m === "doing" ? false : get(d_doing_hfull))(row266.item.v.status); });
bind([d_doing_hfull, row266.item], () => { n4_3.disabled = !!((m) => m === "todo" ? get(d_doing_hfull) : m === "doing" ? false : true)(row266.item.v.status); });
row266.el = r4.childNodes[0];
});
return reg(row266, 266);
});
row221.el = r2.childNodes[0];
});
return reg(row221, 221);
});
bind([d_done_hcount, d_percent_hdone, d_total], () => { n0_4.textContent = ("" + (get(d_total)) + " cards, " + (get(d_done_hcount)) + " done (" + (get(d_percent_hdone)) + "%)"); });
app.appendChild(r0);
on(app, "click", H);
on(app, "input", H);
on(app, "submit", H);
})();
