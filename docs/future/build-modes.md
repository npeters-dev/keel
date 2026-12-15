# Build modes and readable output
> Authority: informational    Tier: 1 (design)    Status: idea, not scheduled

Keel is first the tool an agent uses to build a UI. What the compiler emits is ordinary HTML, CSS and JavaScript with no Keel dependency at run time. This document describes how to make that output good to read and to commit, and how a dev build and a prod build differ. Nothing here is implemented; today `keel build` writes three fixed files (`index.html`, `app.css`, `app.js`) and its output is already deterministic.

## Principle: committing artifacts is the user's choice
Keel does not require or forbid committing build output. In this repository `dist/` is ignored. A team that wants reviewers who do not know Keel to read the shipped code can commit the readable build, and Keel gives them what they need to trust it:
- deterministic output, so diffs contain only real changes;
- a drift check, `keel build --check`, that fails when committed artifacts differ from a fresh build, so artifacts are never edited by hand;
- output that explains itself and points back to the Keel source.

Committed artifacts are a verification layer and an exit path, not a replacement for reviewing the `.keel` diff: the Keel diff is smaller (about 7 times for the Todo) and keeps the intent. A one-line Keel change that causes a very large artifact diff is a signal worth surfacing.

## Modes
| | dev | prod |
|---|---|---|
| Purpose | read, review, debug, commit if wanted | ship |
| Layout | several files (below) | compact: the current three-file layout, or one file |
| JS and CSS | formatted, with comments | minified |
| Runtime | one complete, identical, versioned file | only the parts the program uses, inlined |
| `data-k` attributes | kept (they map a reviewer's comment to a Keel path) | stripped |
| Source maps | optional | to the `.keel` source |

`keel build [--mode dev|prod]`; `dev` is the default. `keel dev` serves the dev build.

## Dev layout
| File | Content | Same in every app of one compiler version |
|---|---|---|
| `index.html` | the page and its templates, indented | no |
| `app.js` | state, derived values, actions, handlers, bindings | no |
| `atoms.css` | the atomic classes this app uses, sorted | no |
| `theme.css` | the theme's custom properties (one file per theme once custom themes exist) | per theme |
| `base.css` | styles of the primitives | yes |
| `keel-runtime.js` | the engine, commented, with a version header | yes |

The files that are identical across apps are vendor files: marked generated, verified by a hash, and diffed only when the compiler is upgraded. A reviewer reads `index.html`, `app.js` and `atoms.css`.

## What it requires of the generator
1. **Named chunks.** The generator produces a list of named chunks (runtime, model, view, base CSS, theme CSS, atoms CSS) and the mode decides the layout: dev writes each as a file, prod concatenates, minifies and drops unused runtime. One representation, two presentations. The `build` op already returns `files [{path, bytes}]`.
2. **Stable names.** Generated names today contain node ids (`row124`, `t2`, `n0_3`), which shift when an unrelated node is inserted and would make artifact diffs noisy. Names should derive from Keel names and paths, or from `:id` where present. This is the one item worth doing before more code depends on the current naming.
3. **Readable markup.** Templates are one line without whitespace because the script finds nodes by child index. Indented markup needs whitespace-insensitive addressing in dev (a small helper) with whitespace stripped in prod, or another addressing scheme.
4. **Explanatory comments** in generated code: section headers, one line per state and derived value (`// derived visible: depends on filter, todos`), and the Keel path of each view node. Names that mirror Keel names are already there (`s_todos`, `d_visible`, `a_add_htodo`).
5. **A separate runtime**, complete and identical in dev, with a version constant. The app code checks `Keel.version` at startup, so a stale runtime paired with newly compiled code is an immediate, clear error.
6. **Source maps** from generated JS to `.keel` spans (the compiler already has spans); `data-k` already maps elements to paths.
7. **Drift check and repo hygiene**: `keel build --check`, and a documented `.gitattributes` for marking generated and vendor files.

## Review flow for reviewers who do not know Keel
They read the committed output, not the Keel. When something looks wrong they comment on a line of generated HTML or JS; the `data-k` attribute or comment next to it carries a Keel path such as `App/VStack[0]/HStack[1]/Input[0]`; the agent resolves that path and patches that node. For these reviewers the guarantees become the trust story: `keel check` and `keel build --check` in CI, the compiler's tests, and ideally a preview or behavior test with the change. Review catches wrong behavior, not wrong intent, as with any generated code.

## Open questions
- Classic scripts or ES modules in dev. Modules give explicit imports but do not load from `file://`, which matters if reviewers open `index.html` by double-clicking. Current leaning: classic scripts with one `Keel` namespace for committed dev output, and modules available under `keel dev`.
- Whether to split `app.js` further into a model file (state, derived, actions) and a view file (templates, handlers, bindings); the dependency is one-way. Wait and see how reviewers read the output.
- Whether the runtime may be split into core and DOM parts, or stays one file in dev (leaning: one file; tree-shaking is a prod concern).
- Where output goes by default and how to configure it.
- How a reviewer's comment is carried to the agent in practice (a convention for referencing `data-k` paths, or tooling).

## Not goals
Editing the artifacts by hand and keeping those edits (an "eject"): it would end the drift check and the agent's ability to patch the typed tree. A team that wants to leave Keel can start from the committed output.
