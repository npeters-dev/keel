var todos = [];
var draft = "";
var filter = "all";
var nextId = 1;

var input = document.getElementById("new-todo");
var addButton = document.getElementById("add");
var listEl = document.getElementById("list");
var countEl = document.getElementById("count");
var filterButtons = {
  all: document.getElementById("filter-all"),
  active: document.getElementById("filter-active"),
  done: document.getElementById("filter-done")
};

function addTodo() {
  var text = draft.trim();
  if (text === "") return;
  todos.push({ id: nextId++, text: text, done: false });
  draft = "";
  render();
}

function setDone(id, done) {
  todos.forEach(function (todo) {
    if (todo.id === id) todo.done = done;
  });
  render();
}

function removeTodo(id) {
  todos = todos.filter(function (todo) {
    return todo.id !== id;
  });
  render();
}

function setFilter(value) {
  filter = value;
  render();
}

function shownTodos() {
  return todos.filter(function (todo) {
    if (filter === "active") return !todo.done;
    if (filter === "done") return todo.done;
    return true;
  });
}

function renderRow(todo) {
  var li = document.createElement("li");
  if (todo.done) li.className = "done";

  var label = document.createElement("label");
  var checkbox = document.createElement("input");
  checkbox.type = "checkbox";
  checkbox.checked = todo.done;
  checkbox.addEventListener("change", function () {
    setDone(todo.id, checkbox.checked);
  });
  label.appendChild(checkbox);
  label.appendChild(document.createTextNode(todo.text));

  var del = document.createElement("button");
  del.type = "button";
  del.setAttribute("aria-label", "Delete");
  del.textContent = "\u00d7";
  del.addEventListener("click", function () {
    removeTodo(todo.id);
  });

  li.appendChild(label);
  li.appendChild(del);
  return li;
}

function render() {
  if (input.value !== draft) input.value = draft;
  addButton.disabled = draft.trim() === "";

  Object.keys(filterButtons).forEach(function (name) {
    filterButtons[name].className = name === filter ? "selected" : "";
  });

  listEl.textContent = "";
  shownTodos().forEach(function (todo) {
    listEl.appendChild(renderRow(todo));
  });

  var left = todos.filter(function (todo) {
    return !todo.done;
  }).length;
  countEl.textContent = left === 0 ? "All done" : left + " left";
}

input.addEventListener("input", function () {
  draft = input.value;
  render();
});
input.addEventListener("keydown", function (event) {
  if (event.key === "Enter") addTodo();
});
addButton.addEventListener("click", addTodo);
filterButtons.all.addEventListener("click", function () { setFilter("all"); });
filterButtons.active.addEventListener("click", function () { setFilter("active"); });
filterButtons.done.addEventListener("click", function () { setFilter("done"); });

render();
