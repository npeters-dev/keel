"use strict";
const todo = require("../../lib/todo.js");
const app = todo.open(process.argv[2]);
todo.baseline(app);
console.log("fix-errors: behavior ok");
