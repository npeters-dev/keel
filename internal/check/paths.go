package check

import (
	"fmt"

	"github.com/npeters-dev/keel/internal/diag"
	"github.com/npeters-dev/keel/internal/ir"
	"github.com/npeters-dev/keel/internal/schema"
)

// pathInfo is the structure of a path expression: a root name and the
// fields selected from it.
type pathInfo struct {
	ok     bool // the expression has the shape of a path
	root   *local
	g      *global
	fields []string
}

// pathRoot reads the shape of a path (a name or a chain of (field ...))
// without reporting anything; resolution errors come from the expression
// check.
func (c *checker) pathRoot(id ir.NodeID, sc *scope) pathInfo {
	n := c.node(id)
	switch {
	case n.Kind == ir.Ident:
		if l := sc.lookup(n.Text); l != nil {
			return pathInfo{ok: true, root: l}
		}
		if g := c.globals[n.Text]; g != nil && g.kind != gAction {
			return pathInfo{ok: true, g: g}
		}
		return pathInfo{ok: true} // unresolved: the expression check reports it
	case n.Kind == ir.List && n.Head == "field" && len(n.Children) == 2:
		inner := c.pathRoot(n.Children[0], sc)
		if inner.ok {
			inner.fields = append(inner.fields, c.node(n.Children[1]).Text)
		}
		return inner
	}
	return pathInfo{}
}

// pathCheck types a path expression and, if writable is set, requires that
// it can be written. It returns the path's type.
func (c *checker) pathCheck(id ir.NodeID, sc *scope, writable bool) Type {
	info := c.pathRoot(id, sc)
	t := c.expr(id, nil, sc)
	if !info.ok {
		c.report(id, diag.E0401NotWritable(c.src, c.label(id), "this expression",
			"a path is a name or a (field ...) chain such as (field t done)"))
		return t
	}
	if writable && !IsInvalid(t) {
		c.requireWritable(id, info)
	}
	return t
}

// requireWritable reports E0401 or E0402 unless the path can be written.
func (c *checker) requireWritable(id ir.NodeID, info pathInfo) {
	n := c.node(id)
	what := c.src.Slice(n.Span)
	if len(what) > 40 {
		what = what[:37] + "..."
	}
	span := c.label(id)
	switch {
	case info.g != nil && info.g.kind == gState:
		return
	case info.g != nil && info.g.kind == gDerived:
		c.report(id, diag.E0401NotWritable(c.src, span, what,
			fmt.Sprintf("%s is derived, so it is read-only; write the state it is computed from", info.g.name)))
	case info.root != nil && info.root.kind == RefParam:
		c.report(id, diag.E0401NotWritable(c.src, span, what,
			"an action parameter is a copy of the argument; write a state or a row of a For instead"))
	case info.root != nil && info.root.fv != nil:
		fv := info.root.fv
		switch {
		case len(info.fields) == 0:
			c.report(id, diag.E0401NotWritable(c.src, span, what, "a row can only be written field by field"))
		case fv.source == "":
			c.report(id, diag.E0401NotWritable(c.src, span, what, fv.reason))
		case info.fields[0] == fv.keyField:
			c.report(id, diag.E0402KeyFieldWrite(c.src, span, fv.keyField))
		}
	case info.root != nil:
		c.report(id, diag.E0401NotWritable(c.src, span, what, "it only names an item inside a query"))
	}
}

// ruleMutation types the mutation forms set, push, remove and toggle. They
// share one rule: the first child is a writable path.
func ruleMutation(c *checker, id ir.NodeID, k *schema.KindDef, expected Type, sc *scope) Type {
	n := c.node(id)
	if len(n.Children) == 0 {
		return Action
	}
	pathID := n.Children[0]
	pt := c.pathCheck(pathID, sc, true)

	switch k.Head {
	case "set":
		if len(n.Children) == 2 {
			t := c.expr(n.Children[1], pt, sc)
			c.expectType(n.Children[1], pt, t)
		}
	case "toggle":
		c.expectType(pathID, Bool, pt)
	case "push", "remove":
		var elem Type
		switch l := pt.(type) {
		case *ListType:
			elem = l.Elem
		default:
			if !IsInvalid(pt) {
				c.report(pathID, diag.E0201TypeMismatch(c.src, c.label(pathID), "a list", pt.String(), ""))
			}
		}
		if len(n.Children) == 2 {
			item := n.Children[1]
			t := c.expr(item, elem, sc)
			c.expectType(item, elem, t)
			if k.Head == "remove" {
				c.checkRemoveKey(n, item, elem)
			}
		}
	}
	return Action
}

// checkRemoveKey checks that the items of a list can be matched by key.
func (c *checker) checkRemoveKey(n *ir.Node, item ir.NodeID, elem Type) {
	field := "id"
	if by, byNode, ok := c.propIdent(n, "by"); ok {
		field = by
		if rec, isRec := elem.(*RecordType); isRec {
			if _, has := rec.Field(by); !has {
				names := rec.FieldNames()
				c.report(byNode, diag.E0204UnknownField(c.src, c.node(byNode).Span, rec.String(), by, names, closest(by, names)))
				return
			}
		}
	}
	c.requireKeyField(item, elem, field, "remove matches items by their key field")
}
