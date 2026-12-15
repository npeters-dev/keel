# Agent interface (CLI and MCP)
> Authority: spec    Tier: mixed    Status: draft

CLI first with JSON output; MCP (Tier 1) wraps the same functions.

| Command / tool | Purpose |
|---|---|
| `check` | Diagnostics. |
| `schema` | Node kinds, props, types, token keys for the theme in scope. |
| `outline` | Compact tree with paths and types. |
| `inspect(path)` | Type, deps, resolved styles, a11y role. |
| `patch(path, form)` | Replace subtree. Transactional: parse, splice, re-check, write only if no errors (`dryRun` supported). |
| `insert` / `remove` / `move` | Structural edits, same response shape. |
| `render(path?)` | Static HTML fragment with binding annotations (not evaluated). |
| `fmt` | Canonical formatting. |
| `build` | Emit html/css/js. |
| `dev` (Tier 1) | Live-reload server + agent API. |
| `spec` (Tier 1) | Compact language spec for agent context. |

Path addressing:
- UI nodes: `Kind[i]` (index among UI siblings) or `#id` when the node has `:id`; `outline` shows ids first. Prefer `:id` anchors for nodes edited repeatedly.
- Role segments: `If/then[0]`, `If/else[0]`, `match/case[0]`, `For[0]` (single child).
- Declarations by name: `state:todos`, `derived:visible`, `action:add-todo`, `theme:brand`, `type:Todo`.
- Mutating tools return the updated outline slice (Tier 0) and `touched: [{old, new}]` (Tier 1) since indexed paths shift on insert/remove.
