"use strict";
// Behavior of the Kanban board of task.md, checked through the fake DOM by
// what is on the page: headings, inputs and buttons by their labels. Cards
// are found in document order, and a card belongs to the column heading
// that precedes it.
const assert = require("node:assert/strict");
const { load } = require("../../lib/page.js");

const page = load(process.argv[2]);

// A browser does not fire a click on a disabled button.
const click = el => { if (!el.disabled) page.click(el); };
const nameOf = b => b.getAttribute("aria-label") || b.textContent;

// Headings are found leniently (`Todo (1)`, `Todo 1`, `Todo: 1`) so that a page
// with a different punctuation is still read; the exact text the task asks for
// is asserted separately, unless KEEL_LENIENT=1 (a second reading of the same
// page that ignores the punctuation, to see whether the rest of the behavior is
// right).
const LENIENT = process.env.KEEL_LENIENT === "1";
const HEADING = /^(Todo|Doing|Done)\s*[:(]?\s*(\d+)\s*\)?$/;
const isHeading = n => /^h[1-6]$/.test(n.tagName) && HEADING.test(n.textContent.trim().replace(/\s+/g, " "));
const isTitle = n => n.tagName === "input" && n.getAttribute("aria-label") === "Title";
const leafTexts = () => page.all(n => n.children.length === 0 && n.textContent.trim() !== "").map(n => n.textContent.trim());

// { Todo: [titles], Doing: [...], Done: [...] } and the heading texts
function board() {
  const cols = { Todo: [], Doing: [], Done: [] };
  const headings = [];
  let cur = null;
  for (const n of page.all(n => isHeading(n) || isTitle(n))) {
    if (isHeading(n)) {
      const m = n.textContent.trim().replace(/\s+/g, " ").match(HEADING);
      cur = m[1];
      const exact = `${m[1]} (${m[2]})`;
      if (!LENIENT) assert.equal(n.textContent.trim(), exact, `the heading must read exactly "${exact}"`);
      headings.push(exact);
    } else {
      assert.ok(cur, "a card appears before any column heading");
      cols[cur].push(n.value);
    }
  }
  return { cols, headings };
}
const cols = () => board().cols;
const headings = () => board().headings;

// the title input of the card with this title
function titleInput(title) {
  const t = page.all(isTitle).filter(i => i.value === title);
  assert.equal(t.length, 1, `exactly one card titled ${JSON.stringify(title)}, found ${t.length}; board: ${JSON.stringify(cols())}`);
  return t[0];
}

function descendants(node, pred, out = []) {
  for (const c of node.children || []) { if (pred(c)) out.push(c); descendants(c, pred, out); }
  return out;
}
// the button of a card: climb from its title input to the smallest element
// that contains exactly one Delete button, then look inside it
function cardButton(title, name) {
  for (let n = titleInput(title).parentNode; n; n = n.parentNode) {
    const del = descendants(n, b => b.tagName === "button" && nameOf(b) === "Delete");
    if (del.length > 1) break;
    if (del.length === 1) {
      const bs = descendants(n, b => b.tagName === "button" && (nameOf(b) === name || (name === "Priority" && nameOf(b).startsWith("Priority: "))));
      assert.equal(bs.length, 1, `card ${JSON.stringify(title)} has ${bs.length} buttons named ${name}`);
      return bs[0];
    }
  }
  throw new Error(`no card container found for ${JSON.stringify(title)}`);
}
const priorityOf = title => nameOf(cardButton(title, "Priority"));
const move = (title, dir) => click(cardButton(title, dir === "left" ? "Move left" : "Move right"));
const canMove = (title, dir) => !cardButton(title, dir === "left" ? "Move left" : "Move right").disabled;

const btn = label => page.tag("button").find(b => nameOf(b) === label);
const newCardInput = () => page.tag("input").find(i => i.getAttribute("aria-label") === "New card");
const add = text => { page.type(newCardInput(), text); page.key(newCardInput(), "Enter"); };
const summary = () => {
  const t = leafTexts().filter(x => / cards?, \d+ done \(\d+%\)$/.test(x));
  assert.equal(t.length, 1, "exactly one summary line: " + JSON.stringify(leafTexts()));
  return t[0];
};
const count = text => leafTexts().filter(x => x === text).length;
const full = () => count("Doing is full (3/3)");
const del = title => click(cardButton(title, "Delete"));

// ---- the page
assert.match(require("fs").readFileSync(process.argv[2] + "/index.html", "utf8"), /<title>Kanban<\/title>/, "the page title");

// ---- start
assert.deepEqual(headings(), ["Todo (1)", "Doing (1)", "Done (1)"]);
assert.deepEqual(cols(), { Todo: ["Write docs"], Doing: ["Fix bug"], Done: ["Release"] });
assert.equal(summary(), "3 cards, 1 done (33%)");
assert.equal(count("Nothing here"), 0);
assert.equal(full(), 0);
assert.equal(priorityOf("Write docs"), "Priority: normal");
assert.equal(priorityOf("Fix bug"), "Priority: high");
assert.equal(priorityOf("Release"), "Priority: low");
assert.equal(canMove("Write docs", "left"), false, "no Move left in Todo");
assert.equal(canMove("Write docs", "right"), true);
assert.equal(canMove("Fix bug", "left"), true);
assert.equal(canMove("Fix bug", "right"), true);
assert.equal(canMove("Release", "left"), true);
assert.equal(canMove("Release", "right"), false, "no Move right in Done");
assert.equal(page.tag("button").filter(b => nameOf(b) === "Add").length, 1);
assert.ok(btn("All") && btn("High priority"), "filter buttons");

// ---- adding
assert.equal(btn("Add").disabled, true, "Add is disabled while the input is empty");
page.type(newCardInput(), "   ");
assert.equal(btn("Add").disabled, true, "Add is disabled for spaces only");
page.type(newCardInput(), "  Alpha  ");
assert.equal(btn("Add").disabled, false);
page.key(newCardInput(), "Enter");
assert.deepEqual(cols().Todo, ["Write docs", "Alpha"], "trimmed title, appended to Todo");
assert.equal(newCardInput().value, "", "the input is emptied");
assert.equal(btn("Add").disabled, true);
assert.equal(priorityOf("Alpha"), "Priority: normal");
page.type(newCardInput(), "Beta");
click(btn("Add"));
assert.deepEqual(cols().Todo, ["Write docs", "Alpha", "Beta"], "the Add button adds too");
assert.deepEqual(headings(), ["Todo (3)", "Doing (1)", "Done (1)"]);
assert.equal(summary(), "5 cards, 1 done (20%)");

// ---- moving, and the order within a column follows creation, not the move
move("Alpha", "right");
assert.deepEqual(cols(), { Todo: ["Write docs", "Beta"], Doing: ["Fix bug", "Alpha"], Done: ["Release"] });
move("Write docs", "right");
assert.deepEqual(cols().Doing, ["Write docs", "Fix bug", "Alpha"], "creation order, not move order");
assert.deepEqual(headings(), ["Todo (1)", "Doing (3)", "Done (1)"]);

// ---- the work in progress limit
assert.equal(full(), 1, "the warning shows while Doing has 3 cards");
assert.equal(canMove("Beta", "right"), false, "a Todo card cannot move into a full Doing");
assert.equal(canMove("Release", "left"), false, "a Done card cannot move into a full Doing");
assert.equal(canMove("Fix bug", "left"), true, "leaving Doing is fine");
assert.equal(canMove("Fix bug", "right"), true);
move("Beta", "right");
assert.deepEqual(cols().Doing, ["Write docs", "Fix bug", "Alpha"], "a blocked move does nothing");
move("Release", "left");
assert.deepEqual(cols().Done, ["Release"], "a blocked move does nothing");

// ---- the limit counts all cards, also when a filter hides some
click(btn("High priority"));
assert.deepEqual(cols(), { Todo: [], Doing: ["Fix bug"], Done: [] }, "only high priority cards");
assert.deepEqual(headings(), ["Todo (0)", "Doing (1)", "Done (0)"], "heading counts follow the filter");
assert.equal(count("Nothing here"), 2);
assert.equal(full(), 1, "Doing is still full although the filter hides two of its cards");
assert.equal(summary(), "5 cards, 1 done (20%)", "the summary ignores the filter");
click(btn("All"));
assert.deepEqual(headings(), ["Todo (1)", "Doing (3)", "Done (1)"]);

// ---- leaving Doing lifts the limit
move("Alpha", "right");
assert.deepEqual(cols(), { Todo: ["Beta"], Doing: ["Write docs", "Fix bug"], Done: ["Release", "Alpha"] });
assert.equal(full(), 0, "the warning is gone");
assert.equal(canMove("Beta", "right"), true);
assert.equal(canMove("Release", "left"), true);
assert.equal(summary(), "5 cards, 2 done (40%)");

// ---- priority cycles, and the filter follows it
click(cardButton("Beta", "Priority"));
assert.equal(priorityOf("Beta"), "Priority: high");
click(cardButton("Beta", "Priority"));
assert.equal(priorityOf("Beta"), "Priority: low");
click(cardButton("Beta", "Priority"));
assert.equal(priorityOf("Beta"), "Priority: normal");
click(cardButton("Write docs", "Priority"));
assert.equal(priorityOf("Write docs"), "Priority: high");
click(btn("High priority"));
assert.deepEqual(cols(), { Todo: [], Doing: ["Write docs", "Fix bug"], Done: [] });
click(cardButton("Fix bug", "Priority")); // high -> low: leaves the filtered view
assert.deepEqual(cols().Doing, ["Write docs"]);
click(btn("All"));
assert.equal(priorityOf("Fix bug"), "Priority: low");
click(cardButton("Fix bug", "Priority"));
click(cardButton("Fix bug", "Priority"));
assert.equal(priorityOf("Fix bug"), "Priority: high");

// ---- editing a title in place
page.type(titleInput("Fix bug"), "Fix crash");
assert.deepEqual(cols().Doing, ["Write docs", "Fix crash"], "the card stays where it is");
assert.equal(priorityOf("Fix crash"), "Priority: high", "and keeps its other fields");
assert.equal(summary(), "5 cards, 2 done (40%)");

// ---- deleting, the summary rounds down and survives an empty board
del("Release");
assert.deepEqual(cols().Done, ["Alpha"]);
assert.equal(summary(), "4 cards, 1 done (25%)");
del("Beta");
assert.equal(count("Nothing here"), 1);
assert.equal(summary(), "3 cards, 1 done (33%)");
del("Write docs"); del("Fix crash");
assert.equal(summary(), "1 cards, 1 done (100%)", "always `cards`");
del("Alpha");
assert.deepEqual(cols(), { Todo: [], Doing: [], Done: [] });
assert.deepEqual(headings(), ["Todo (0)", "Doing (0)", "Done (0)"]);
assert.equal(count("Nothing here"), 3);
assert.equal(summary(), "0 cards, 0 done (0%)", "no division by zero");
add("Again");
assert.deepEqual(cols().Todo, ["Again"], "the board works after it was emptied");
assert.equal(summary(), "1 cards, 0 done (0%)");

console.log("kanban: behavior ok");
