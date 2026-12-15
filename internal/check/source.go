package check

import (
	"github.com/npeters-dev/keel/internal/ir"
)

// sourceResult is where a list's items come from.
type sourceResult struct {
	state  string // the state list; "" if there is none
	reason string // why there is none
}

// source computes the single state list that the items of a list
// expression come from, so that writes to a row can be written back to it.
//
//	a state reference                -> that state
//	where                            -> the source of its :in list
//	a derived reference              -> the source of its definition
//	match / if                       -> the common source of all branches
//	anything else                    -> no source
func (c *checker) source(id ir.NodeID, sc *scope) sourceResult {
	n := c.node(id)
	switch {
	case n.Kind == ir.Ident:
		if l := sc.lookup(n.Text); l != nil {
			if l.fv != nil {
				return sourceResult{reason: "the rows of an enclosing For cannot be iterated and written back"}
			}
			return sourceResult{reason: n.Text + " is not a state list"}
		}
		g := c.globals[n.Text]
		switch {
		case g == nil:
			return sourceResult{reason: n.Text + " is not a state list"}
		case g.kind == gState:
			return sourceResult{state: g.name}
		case g.kind == gDerived:
			return c.derivedSource(g)
		}
		return sourceResult{reason: n.Text + " is not a state list"}

	case n.Kind == ir.List && n.Head == "where":
		if in, ok := n.Prop("in"); ok {
			return c.source(in, sc)
		}

	case n.Kind == ir.List && n.Head == "if" && len(n.Children) == 3:
		return c.commonSource("if", []ir.NodeID{n.Children[1], n.Children[2]}, sc)

	case n.Kind == ir.List && n.Head == "match" && len(n.Children) > 1:
		var values []ir.NodeID
		for _, cs := range n.Children[1:] {
			if cn := c.node(cs); len(cn.Children) == 2 {
				values = append(values, cn.Children[1])
			}
		}
		return c.commonSource("match", values, sc)

	case n.Kind == ir.List && n.Head == "list":
		return sourceResult{reason: "a (list ...) literal is not a state list"}

	case n.Kind == ir.List:
		return sourceResult{reason: "(" + n.Head + " ...) builds a new value, so its items are copies of the state"}
	}
	return sourceResult{reason: "the list is not a state list"}
}

func (c *checker) commonSource(what string, branches []ir.NodeID, sc *scope) sourceResult {
	var first sourceResult
	for i, b := range branches {
		r := c.source(b, sc)
		if r.state == "" {
			return r
		}
		if i == 0 {
			first = r
		} else if r.state != first.state {
			return sourceResult{reason: "the branches of the " + what + " come from different lists (" + first.state + " and " + r.state + ")"}
		}
	}
	return first
}

// derivedSource is the source of a derived value's definition, computed
// once. A derived value in the middle of being analyzed has no source.
func (c *checker) derivedSource(g *global) sourceResult {
	if r, ok := c.derivedSrc[g.name]; ok {
		return r
	}
	c.derivedSrc[g.name] = sourceResult{reason: g.name + " depends on itself"}
	r := sourceResult{reason: g.name + " has no definition"}
	if g.value != 0 {
		r = c.source(g.value, (&scope{}).child())
	}
	c.derivedSrc[g.name] = r
	return r
}
