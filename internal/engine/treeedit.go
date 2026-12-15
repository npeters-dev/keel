package engine

import (
	"strings"

	"github.com/npeters-dev/keel/internal/ir"
	"github.com/npeters-dev/keel/internal/path"
)

// clone copies a tree. Node ids are preserved, so ids resolved on the
// original stay valid on the copy.
func clone(t *ir.Tree) *ir.Tree {
	c := &ir.Tree{Src: t.Src, Nodes: make([]ir.Node, len(t.Nodes)), Roots: append([]ir.NodeID(nil), t.Roots...)}
	copy(c.Nodes, t.Nodes)
	for i := range c.Nodes {
		n := &c.Nodes[i]
		n.Props = append([]ir.Prop(nil), n.Props...)
		n.Children = append([]ir.NodeID(nil), n.Children...)
	}
	return c
}

// graft copies the subtree at id in src into dst below parent (0 for the
// file level) and returns the new root.
func graft(dst, src *ir.Tree, id, parent ir.NodeID) ir.NodeID {
	n := *src.Node(id)
	props, children := n.Props, n.Children
	n.Props, n.Children, n.Parent = nil, nil, parent
	newID := dst.Add(n)
	for _, p := range props {
		v := graft(dst, src, p.Value, newID)
		nn := dst.Node(newID)
		nn.Props = append(nn.Props, ir.Prop{Key: p.Key, KeySpan: p.KeySpan, Value: v})
	}
	for _, c := range children {
		v := graft(dst, src, c, newID)
		nn := dst.Node(newID)
		nn.Children = append(nn.Children, v)
	}
	return newID
}

// siblings returns the list that holds the children of parent (the roots
// for parent 0).
func siblings(t *ir.Tree, parent ir.NodeID) *[]ir.NodeID {
	if parent == 0 {
		return &t.Roots
	}
	return &t.Node(parent).Children
}

func indexOf(list []ir.NodeID, id ir.NodeID) int {
	for i, x := range list {
		if x == id {
			return i
		}
	}
	return -1
}

// isProp reports whether id is the value of a prop of its parent.
func isProp(t *ir.Tree, id ir.NodeID) bool {
	p := t.Node(id).Parent
	if p == 0 {
		return false
	}
	for _, pr := range t.Node(p).Props {
		if pr.Value == id {
			return true
		}
	}
	return false
}

// replace puts repl where old was: a prop value, a child or a root.
func replace(t *ir.Tree, old, repl ir.NodeID) {
	p := t.Node(old).Parent
	t.Node(repl).Parent = p
	if p != 0 {
		pn := t.Node(p)
		for i := range pn.Props {
			if pn.Props[i].Value == old {
				pn.Props[i].Value = repl
				return
			}
		}
	}
	list := siblings(t, p)
	if i := indexOf(*list, old); i >= 0 {
		(*list)[i] = repl
	}
}

// detach removes a node from its parent. Nodes stay in the arena, so
// nothing else changes.
func detach(t *ir.Tree, id ir.NodeID) {
	p := t.Node(id).Parent
	if p != 0 {
		pn := t.Node(p)
		for i := range pn.Props {
			if pn.Props[i].Value == id {
				pn.Props = append(pn.Props[:i], pn.Props[i+1:]...)
				return
			}
		}
	}
	list := siblings(t, p)
	if i := indexOf(*list, id); i >= 0 {
		*list = append((*list)[:i], (*list)[i+1:]...)
	}
}

// attach inserts id below parent at index i.
func attach(t *ir.Tree, parent, id ir.NodeID, i int) {
	t.Node(id).Parent = parent
	list := siblings(t, parent)
	*list = append(*list, 0)
	copy((*list)[i+1:], (*list)[i:])
	(*list)[i] = id
}

// within reports whether id is root or below it.
func below(t *ir.Tree, root, id ir.NodeID) bool {
	for cur := id; cur != 0; cur = t.Node(cur).Parent {
		if cur == root {
			return true
		}
	}
	return false
}

// position resolves "first", "last", "before:<path>" or "after:<path>" to
// an index among the children of parent. skip is a node that is about to
// leave the list (a node being moved) and does not count.
func position(t *ir.Tree, parent ir.NodeID, pos string, skip ir.NodeID) (int, *Error) {
	list := *siblings(t, parent)
	if skip != 0 {
		var kept []ir.NodeID
		for _, x := range list {
			if x != skip {
				kept = append(kept, x)
			}
		}
		list = kept
	}
	switch {
	case pos == "" || pos == "last":
		return len(list), nil
	case pos == "first":
		return 0, nil
	case strings.HasPrefix(pos, "before:") || strings.HasPrefix(pos, "after:"):
		which, anchor, _ := strings.Cut(pos, ":")
		id, err := path.Resolve(t, anchor)
		if err != nil {
			return 0, errNoAnchor(t, parent, which, anchor)
		}
		i := indexOf(list, id)
		if i < 0 || id == skip {
			return 0, errInput("%q is not a child of the parent (or is the node being moved), so it cannot anchor %q", anchor, which)
		}
		if which == "after" {
			i++
		}
		return i, nil
	}
	return 0, errInput("position must be first, last, before:<path> or after:<path>, got %q", pos)
}

// parentOf resolves a parent path; "" is the file level.
func parentOf(t *ir.Tree, p string) (ir.NodeID, *Error) {
	if p == "" {
		return 0, nil
	}
	id, err := path.Resolve(t, p)
	if err != nil {
		return 0, errNoNode(p, err)
	}
	if t.Node(id).Kind != ir.List {
		return 0, errInput("%q is an atom and cannot have children", p)
	}
	return id, nil
}
