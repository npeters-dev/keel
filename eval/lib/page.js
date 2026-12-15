"use strict";
// The page loader of the behavior scripts. Generated Keel pages run in the
// dependency-free fake DOM; hand-written web pages (KEEL_MODE=web) need a
// real DOM and run in jsdom. KEEL_DOM=jsdom forces jsdom for either, which is
// how the adapter is checked against the generated pages.
if (process.env.KEEL_MODE === "web" || process.env.KEEL_DOM === "jsdom") {
  module.exports = require("./jsdom-page.js");
} else {
  module.exports = require("../../testdata/gen/dom/minidom.js");
}
