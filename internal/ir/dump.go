package ir

import (
	"fmt"
	"strconv"
	"strings"
)

// Dump renders the tree as an indented listing with node IDs and byte
// spans. It is a debugging aid and the format of the parse goldens.
func Dump(t *Tree) string {
	var b strings.Builder
	for _, r := range t.Roots {
		dumpNode(&b, t, r, 0, "")
	}
	return b.String()
}

func dumpNode(b *strings.Builder, t *Tree, id NodeID, depth int, prefix string) {
	n := t.Node(id)
	b.WriteString(strings.Repeat("  ", depth))
	b.WriteString(prefix)
	fmt.Fprintf(b, "#%d %s", n.ID, n.Kind)
	switch n.Kind {
	case List:
		if n.Head != "" {
			b.WriteString(" " + n.Head)
		} else {
			b.WriteString(" <headless>")
		}
	case Int:
		b.WriteString(" " + strconv.FormatInt(n.Int, 10))
	case Bool:
		b.WriteString(" " + strconv.FormatBool(n.Bool))
	case Str:
		b.WriteString(" " + strconv.Quote(n.Text))
	case Ident, Keyword:
		b.WriteString(" " + n.Text)
	}
	fmt.Fprintf(b, " @%d-%d\n", n.Span.Start, n.Span.End)
	for _, p := range n.Props {
		dumpNode(b, t, p.Value, depth+1, ":"+p.Key+" ")
	}
	for _, c := range n.Children {
		dumpNode(b, t, c, depth+1, "")
	}
}
