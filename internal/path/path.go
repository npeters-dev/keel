// Package path gives every node of a tree a stable textual address and
// resolves addresses back to nodes. See docs/agent-interface.md.
//
//	path    := segment ("/" segment)*
//	segment := "#" id          a node with :id
//	         | head ":" name   a declaration with :name (state, derived, action, type, theme)
//	         | Head            a file-level node: App or keel
//	         | Kind "[" i "]"  a UI child: the i-th UI child of its parent
//	         | head "[" j "]"  any other child: the j-th child with that head
//	         | "$" k           an atom child: the k-th child overall
//	         | ":" key         a prop value
//
// Named declarations are absolute: `state:todos` is the path of that
// state wherever it sits, and descendants continue from it. A path may
// also start with `#id` as a shorthand for the node with that :id.
package path

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/npeters-dev/keel/internal/ir"
	"github.com/npeters-dev/keel/internal/schema"
)

// Of returns the address of node id.
func Of(t *ir.Tree, id ir.NodeID) string {
	var segs []string
	for cur := id; cur != 0; {
		n := t.Node(cur)
		seg, absolute := segment(t, n)
		segs = append(segs, seg)
		if absolute {
			break
		}
		cur = n.Parent
	}
	for i, j := 0, len(segs)-1; i < j; i, j = i+1, j-1 {
		segs[i], segs[j] = segs[j], segs[i]
	}
	return strings.Join(segs, "/")
}

// segment returns the segment for n and whether it starts an absolute path.
func segment(t *ir.Tree, n *ir.Node) (string, bool) {
	if n.Parent == 0 {
		return rootSegment(t, n)
	}
	parent := t.Node(n.Parent)
	for _, p := range parent.Props {
		if p.Value == n.ID {
			return ":" + p.Key, false
		}
	}
	if n.Kind == ir.List {
		if name, ok := declName(t, n); ok {
			return n.Head + ":" + name, true
		}
		if id, ok := idOf(t, n); ok {
			return "#" + id, false
		}
		head := headLabel(n)
		if isUI(n.Head) {
			i := 0
			for _, c := range parent.Children {
				if c == n.ID {
					break
				}
				if cn := t.Node(c); cn.Kind == ir.List && isUI(cn.Head) {
					i++
				}
			}
			return fmt.Sprintf("%s[%d]", head, i), false
		}
		j := 0
		for _, c := range parent.Children {
			if c == n.ID {
				break
			}
			if cn := t.Node(c); cn.Kind == ir.List && cn.Head == n.Head {
				j++
			}
		}
		return fmt.Sprintf("%s[%d]", head, j), false
	}
	for i, c := range parent.Children {
		if c == n.ID {
			return fmt.Sprintf("$%d", i), false
		}
	}
	return "$?", false
}

func rootSegment(t *ir.Tree, n *ir.Node) (string, bool) {
	if n.Kind != ir.List {
		for i, r := range t.Roots {
			if r == n.ID {
				return fmt.Sprintf("$%d", i), true
			}
		}
		return "$?", true
	}
	if name, ok := declName(t, n); ok {
		return n.Head + ":" + name, true
	}
	if id, ok := idOf(t, n); ok {
		return "#" + id, true
	}
	if n.Head == "App" || n.Head == "keel" {
		return n.Head, true
	}
	j := 0
	for _, r := range t.Roots {
		if r == n.ID {
			break
		}
		if t.Node(r).Kind == ir.List && t.Node(r).Head == n.Head {
			j++
		}
	}
	return fmt.Sprintf("%s[%d]", headLabel(n), j), true
}

func headLabel(n *ir.Node) string {
	if n.Head == "" {
		return "_"
	}
	return n.Head
}

func isUI(head string) bool {
	k, ok := schema.Lookup(head)
	return ok && k.Class == schema.ClassUI
}

// declName returns the :name of a named declaration kind.
func declName(t *ir.Tree, n *ir.Node) (string, bool) {
	k, ok := schema.Lookup(n.Head)
	if !ok || k.Declares == nil {
		return "", false
	}
	v, ok := n.Prop(k.Declares.NameProp)
	if !ok {
		return "", false
	}
	if vn := t.Node(v); vn.Kind == ir.Ident && vn.Text != "" {
		return vn.Text, true
	}
	return "", false
}

func idOf(t *ir.Tree, n *ir.Node) (string, bool) {
	v, ok := n.Prop("id")
	if !ok {
		return "", false
	}
	if vn := t.Node(v); vn.Kind == ir.Str && vn.Text != "" && !strings.ContainsAny(vn.Text, "/ ") {
		return vn.Text, true
	}
	return "", false
}

// NotFoundError says where resolution stopped and what was available.
type NotFoundError struct {
	Path       string   // the path that was asked for
	Resolved   string   // the longest prefix that resolved ("" if none)
	Candidates []string // addresses of the children and props of the last node resolved
}

func (e *NotFoundError) Error() string {
	if e.Resolved == "" {
		return fmt.Sprintf("no node at %q", e.Path)
	}
	return fmt.Sprintf("no node at %q (resolved up to %q)", e.Path, e.Resolved)
}

// Resolve finds the node at address p.
func Resolve(t *ir.Tree, p string) (ir.NodeID, error) {
	if p == "" {
		return 0, &NotFoundError{Path: p}
	}
	segs := strings.Split(p, "/")
	var cur ir.NodeID
	for i, s := range segs {
		next := step(t, cur, s, i == 0)
		if next == 0 {
			return 0, notFound(t, p, cur)
		}
		cur = next
	}
	return cur, nil
}

func notFound(t *ir.Tree, p string, last ir.NodeID) error {
	e := &NotFoundError{Path: p}
	var kids []ir.NodeID
	if last == 0 {
		kids = t.Roots
	} else {
		e.Resolved = Of(t, last)
		n := t.Node(last)
		for _, pr := range n.Props {
			kids = append(kids, pr.Value)
		}
		kids = append(kids, n.Children...)
	}
	for _, k := range kids {
		if len(e.Candidates) == 20 {
			break
		}
		e.Candidates = append(e.Candidates, Of(t, k))
	}
	return e
}

// step resolves one segment below cur (cur == 0 means the file).
func step(t *ir.Tree, cur ir.NodeID, seg string, first bool) ir.NodeID {
	var props []ir.Prop
	var kids []ir.NodeID
	if cur == 0 {
		kids = t.Roots
	} else {
		n := t.Node(cur)
		props, kids = n.Props, n.Children
	}

	switch {
	case strings.HasPrefix(seg, ":"):
		for _, pr := range props {
			if pr.Key == seg[1:] {
				return pr.Value
			}
		}
		return 0

	case strings.HasPrefix(seg, "#"):
		id := seg[1:]
		if first {
			return findByID(t, id)
		}
		for _, k := range kids {
			if kn := t.Node(k); kn.Kind == ir.List {
				if v, ok := idOf(t, kn); ok && v == id {
					return k
				}
			}
		}
		return 0

	case strings.HasPrefix(seg, "$"):
		k, err := strconv.Atoi(seg[1:])
		if err != nil || k < 0 || k >= len(kids) || t.Node(kids[k]).Kind == ir.List {
			return 0
		}
		return kids[k]
	}

	if first {
		if head, name, ok := strings.Cut(seg, ":"); ok {
			return findDecl(t, head, name)
		}
	}
	head, idx := seg, -1
	if open := strings.IndexByte(seg, '['); open > 0 && strings.HasSuffix(seg, "]") {
		head = seg[:open]
		n, err := strconv.Atoi(seg[open+1 : len(seg)-1])
		if err != nil || n < 0 {
			return 0
		}
		idx = n
	}
	if head == "_" {
		head = ""
	}
	if idx < 0 {
		if !first {
			return 0
		}
		idx = 0 // a bare file-level head means the first such node
	}
	count := 0
	for _, k := range kids {
		kn := t.Node(k)
		if kn.Kind != ir.List {
			continue
		}
		if isUI(head) && cur != 0 {
			if isUI(kn.Head) {
				if count == idx && kn.Head == head {
					return k
				}
				count++
			}
			continue
		}
		if kn.Head == head {
			if count == idx {
				return k
			}
			count++
		}
	}
	return 0
}

func findByID(t *ir.Tree, id string) ir.NodeID {
	var found ir.NodeID
	t.WalkAll(func(n *ir.Node) {
		if found != 0 || n.Kind != ir.List {
			return
		}
		if v, ok := idOf(t, n); ok && v == id {
			found = n.ID
		}
	})
	return found
}

func findDecl(t *ir.Tree, head, name string) ir.NodeID {
	var found ir.NodeID
	t.WalkAll(func(n *ir.Node) {
		if found != 0 || n.Kind != ir.List || n.Head != head {
			return
		}
		if nm, ok := declName(t, n); ok && nm == name {
			found = n.ID
		}
	})
	return found
}
