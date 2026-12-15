package ir

import "testing"

func TestSourcePosition(t *testing.T) {
	src := NewSource("t.keel", []byte("ab\ncdé\n\nx"))
	cases := []struct {
		off       int
		line, col int
	}{
		{0, 1, 1}, {1, 1, 2}, {2, 1, 3}, // 'a' 'b' '\n'
		{3, 2, 1}, {4, 2, 2},
		{5, 2, 3},            // before é
		{7, 2, 4},            // after é (2 bytes), code point col
		{8, 3, 1}, {9, 4, 1}, // empty line, then x
		{10, 4, 2}, {99, 4, 2}, // end and clamped
		{-5, 1, 1},
	}
	for _, c := range cases {
		l, col := src.Position(c.off)
		if l != c.line || col != c.col {
			t.Errorf("Position(%d) = %d:%d, want %d:%d", c.off, l, col, c.line, c.col)
		}
	}
}

func TestSourceSlice(t *testing.T) {
	src := NewSource("t", []byte("hello"))
	if got := src.Slice(Span{1, 3}); got != "el" {
		t.Errorf("Slice = %q", got)
	}
	if got := src.Slice(Span{3, 99}); got != "" {
		t.Errorf("out of range Slice = %q, want empty", got)
	}
}

func buildTree(label string) *Tree {
	tr := NewTree(NewSource("t", nil))
	root := tr.Add(Node{Kind: List, Head: "Text"})
	val := tr.Add(Node{Kind: Str, Text: label, Parent: root})
	child := tr.Add(Node{Kind: Int, Int: 7, Parent: root})
	n := tr.Node(root)
	n.Props = []Prop{{Key: "text", Value: val}}
	n.Children = []NodeID{child}
	tr.Roots = []NodeID{root}
	return tr
}

func TestTreeBasics(t *testing.T) {
	tr := buildTree("x")
	if len(tr.Nodes) != 4 || tr.Nodes[0].ID != 0 {
		t.Fatalf("sentinel layout wrong: %d nodes", len(tr.Nodes))
	}
	root := tr.Node(tr.Roots[0])
	if v, ok := root.Prop("text"); !ok || tr.Node(v).Text != "x" {
		t.Errorf("Prop lookup failed")
	}
	if _, ok := root.Prop("nope"); ok {
		t.Errorf("unexpected prop")
	}
	var order []NodeKind
	tr.WalkAll(func(n *Node) { order = append(order, n.Kind) })
	want := []NodeKind{List, Str, Int} // props before children
	if len(order) != len(want) {
		t.Fatalf("walk visited %v", order)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Errorf("walk order %v, want %v", order, want)
		}
	}
}

func TestNodePanicsOnInvalidID(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("expected panic for NodeID 0")
		}
	}()
	buildTree("x").Node(0)
}

func TestEqual(t *testing.T) {
	a, b := buildTree("x"), buildTree("x")
	if !Equal(a, b) {
		t.Error("identical trees should be equal")
	}
	b.Nodes[2].Span = Span{5, 9} // spans are ignored
	if !Equal(a, b) {
		t.Error("spans must be ignored")
	}
	if Equal(a, buildTree("y")) {
		t.Error("different text should differ")
	}
}

func TestDump(t *testing.T) {
	got := Dump(buildTree("x"))
	want := "#1 List Text @0-0\n  :text #2 Str \"x\" @0-0\n  #3 Int 7 @0-0\n"
	if got != want {
		t.Errorf("Dump =\n%s\nwant\n%s", got, want)
	}
}
