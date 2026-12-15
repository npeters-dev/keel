package ir

// Equal reports whether a and b have the same structure, ignoring spans,
// node IDs and source text. It is used by round-trip tests.
func Equal(a, b *Tree) bool {
	if len(a.Roots) != len(b.Roots) {
		return false
	}
	for i := range a.Roots {
		if !equalNode(a, a.Roots[i], b, b.Roots[i]) {
			return false
		}
	}
	return true
}

func equalNode(a *Tree, x NodeID, b *Tree, y NodeID) bool {
	n, m := a.Node(x), b.Node(y)
	if n.Kind != m.Kind || n.Head != m.Head || n.Text != m.Text || n.Int != m.Int || n.Bool != m.Bool {
		return false
	}
	if len(n.Props) != len(m.Props) || len(n.Children) != len(m.Children) {
		return false
	}
	for i := range n.Props {
		if n.Props[i].Key != m.Props[i].Key || !equalNode(a, n.Props[i].Value, b, m.Props[i].Value) {
			return false
		}
	}
	for i := range n.Children {
		if !equalNode(a, n.Children[i], b, m.Children[i]) {
			return false
		}
	}
	return true
}
