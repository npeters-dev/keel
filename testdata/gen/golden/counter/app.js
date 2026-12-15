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
let depth = 0;
const mark = s => { for (const d of s.deps) { d.dirty = true; mark(d); } for (const f of s.subs) pend.add(f); };
const flush = () => { while (pend.size) { const fs = [...pend]; pend.clear(); fs.forEach(f => f()); } };
const batch = fn => { depth++; try { fn(); } finally { if (!--depth) flush(); } };
const put = (s, v) => { if (!Object.is(s.v, v)) { s.v = v; mark(s); } };
const bind = (ds, fn) => { ds.forEach(d => d.subs.add(fn)); fn(); };
const tpl = id => document.getElementById(id).content.cloneNode(true);
const on = (root, type, H) => root.addEventListener(type, e => {
  const a = "data-h-" + type, el = e.target.closest("[" + a + "]");
  if (el && root.contains(el)) batch(() => H[el.getAttribute(a)](el));
});
const eq = (a, b) => a === b || (a && b && typeof a == "object" && typeof b == "object" &&
  Object.keys(a).length == Object.keys(b).length && Object.keys(a).every(k => eq(a[k], b[k])));
const nextId = l => l.reduce((m, x) => Math.max(m, x.id), 0) + 1;
const setIn = (o, ks, v) => ks.length ? { ...o, [ks[0]]: setIn(o[ks[0]], ks.slice(1), v) } : v;
const div = (a, b) => { if (!b) throw new RangeError("division by zero"); return Math.trunc(a / b); };
const mod = (a, b) => { if (!b) throw new RangeError("division by zero"); return a % b; };
// ---- state ----
const s_count = sig(0);
// ---- handlers ----
const H = [
(el) => {
put(s_count, (s_count.v + 1));
},
];
// ---- view ----
const app = document.getElementById("app");
const r0 = tpl("t0");
const n0 = r0.childNodes[0].childNodes[0];
bind([s_count], () => { n0.textContent = ("Count: " + (s_count.v)); });
app.appendChild(r0);
on(app, "click", H);
})();
