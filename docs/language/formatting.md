# Canonical formatting
> Authority: spec    Tier: 0    Status: draft

`keel fmt` prints every file in exactly one layout. The output is deterministic and idempotent: formatting formatted source returns it unchanged. Mutating ops print the whole file this way (see [../agent-interface.md](../agent-interface.md)), so diffs stay small and reviewable.

## Rules
- **Version node.** The output always starts with `(keel :version N)`; it is added if missing. A blank line follows it.
- **Prop order.** Within a node, props come first, then children. Props are ordered by the schema's canonical order (`:id`, the kind's own props, the props of its groups in order, `:note`); props the schema does not list (record fields, props of unknown kinds) keep their source order after the listed ones.
- **Flat when it fits.** A node is printed on one line, with single spaces, if it fits in 80 columns from its starting column.
- **Otherwise broken.** The head and as many props as fit stay on the first line. A prop that does not fit starts a new line indented by two, and the next props fill that line. A prop whose value is itself broken is followed by a new line for the next prop. Leading atom children (such as the scrutinee of `match`) stay on the head line while they fit. All other children go on their own lines, indented by two more than the node's line. The closing `)` follows the last item with no line of its own.
- **Top level.** One node per line group; a blank line separates adjacent top-level nodes with different heads, none between nodes with the same head.
- **Whitespace.** No trailing whitespace, no tabs for indentation, exactly one final newline, no other blank lines.
- **Strings** are written with the escapes `\"`, `\\` and `\n`; every other character is written as is.
- **Integers** are written in decimal.

## Errors
Formatting needs a parsed tree. `keel fmt` refuses a file that has parse errors and prints the diagnostics instead, with one exception: a prop after a child (E0008) is fixed by formatting itself, because props are always printed before children. `keel fmt` only prints; `keel fmt -w` rewrites the file through the `write` op, so it also refuses a file that has other errors.
