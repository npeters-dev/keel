"use strict";
// Keys identify rows; a duplicate key is a loud error, not silent breakage.
const assert = require("node:assert/strict");
const { load } = require("./minidom.js");
assert.throws(() => load(process.argv[2]), /duplicate key 1/);
console.log("dupkey ok");
