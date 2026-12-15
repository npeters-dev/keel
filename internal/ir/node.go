package ir

// NodeID indexes Tree.Nodes. The zero value is the invalid sentinel.
type NodeID int32

// NodeKind says what a node is. Only List nodes have a Head, Props and
// Children; the other kinds are atoms.
type NodeKind uint8

const (
	List NodeKind = iota
	Int
	Str
	Bool
	Ident
	Keyword
)

var kindNames = [...]string{"List", "Int", "Str", "Bool", "Ident", "Keyword"}

func (k NodeKind) String() string {
	if int(k) < len(kindNames) {
		return kindNames[k]
	}
	return "Invalid"
}

// Prop is one `:key value` pair of a List node.
type Prop struct {
	Key     string
	KeySpan Span
	Value   NodeID
}

// Node is generic: there are no per-kind structs. Typed access comes from
// the schema table.
type Node struct {
	ID     NodeID
	Parent NodeID
	Kind   NodeKind
	Span   Span

	Head string // List only; empty if the head was missing (parse error)
	Text string // Str value, Ident name, Keyword name (without the colon)
	Int  int64
	Bool bool

	Props    []Prop   // List only, in source order
	Children []NodeID // List only
}

// Prop returns the value of the first prop with the given key.
func (n *Node) Prop(key string) (NodeID, bool) {
	for _, p := range n.Props {
		if p.Key == key {
			return p.Value, true
		}
	}
	return 0, false
}

// Tree is an arena of nodes. Nodes[0] is a sentinel so that a zero NodeID
// is never valid.
type Tree struct {
	Src   *Source
	Nodes []Node
	Roots []NodeID
}

// NewTree returns an empty tree for src.
func NewTree(src *Source) *Tree {
	return &Tree{Src: src, Nodes: make([]Node, 1)}
}

// Add appends n, assigns its ID and returns it.
func (t *Tree) Add(n Node) NodeID {
	id := NodeID(len(t.Nodes))
	n.ID = id
	t.Nodes = append(t.Nodes, n)
	return id
}

// Node returns the node with the given ID. It panics on an invalid ID,
// which is a programming error and never caused by user input.
func (t *Tree) Node(id NodeID) *Node {
	if id <= 0 || int(id) >= len(t.Nodes) {
		panic("ir: invalid NodeID")
	}
	return &t.Nodes[id]
}

// Walk visits id and its descendants in pre-order: a List's props (in
// source order) come before its children.
func (t *Tree) Walk(id NodeID, fn func(*Node)) {
	n := t.Node(id)
	fn(n)
	for _, p := range n.Props {
		t.Walk(p.Value, fn)
	}
	for _, c := range n.Children {
		t.Walk(c, fn)
	}
}

// WalkAll visits every root.
func (t *Tree) WalkAll(fn func(*Node)) {
	for _, r := range t.Roots {
		t.Walk(r, fn)
	}
}
