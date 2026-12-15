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
const n0 = r0.childNodes[0].childNodes[1];
const n1 = r0.childNodes[0].childNodes[2];
const n2 = r0.childNodes[0].childNodes[3];
const n3 = r0.childNodes[0].childNodes[4];
const n4 = r0.childNodes[0].childNodes[5];
const n5 = r0.childNodes[0].childNodes[6];
const n6 = r0.childNodes[0].childNodes[7];
const n7 = r0.childNodes[0].childNodes[8];
const n8 = r0.childNodes[0].childNodes[9];
bind([d_arith], () => { n0.textContent = get(d_arith); });
bind([d_cmp], () => { n1.textContent = get(d_cmp); });
bind([d_logic], () => { n2.textContent = get(d_logic); });
bind([d_shown], () => { n3.textContent = get(d_shown); });
bind([d_info], () => { n4.textContent = get(d_info); });
bind([d_picked], () => { n5.textContent = get(d_picked); });
bind([d_chosen], () => { n6.textContent = get(d_chosen); });
bind([d_same], () => { n7.textContent = get(d_same); });
bind([d_nested], () => { n8.textContent = get(d_nested); });
app.appendChild(r0);
on(app, "click", H);
})();
