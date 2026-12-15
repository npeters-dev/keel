package check

import "github.com/npeters-dev/keel/internal/ir"

// headIdentSpan is the span of the head identifier of a list node.
func headIdentSpan(src *ir.Source, n *ir.Node) ir.Span {
	i := n.Span.Start + 1
	for i < len(src.Text) && isSpace(src.Text[i]) {
		i++
	}
	return ir.Span{Start: i, End: i + len(n.Head)}
}

// labelSpan is the span used to point at a node: "(Head" for lists, the
// whole atom otherwise. Pointing at the opening keeps diagnostics short
// even when a form spans many lines.
func labelSpan(src *ir.Source, n *ir.Node) ir.Span {
	if n.Kind != ir.List {
		return n.Span
	}
	return ir.Span{Start: n.Span.Start, End: headIdentSpan(src, n).End}
}
