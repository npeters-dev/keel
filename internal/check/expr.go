package check

import (
	"fmt"

	"github.com/npeters-dev/keel/internal/diag"
	"github.com/npeters-dev/keel/internal/ir"
	"github.com/npeters-dev/keel/internal/schema"
)

// exprRule types one expression kind that the table cannot describe by
// slots and props alone. Rules are named by KindDef.Rule.
type exprRule func(c *checker, id ir.NodeID, k *schema.KindDef, expected Type, sc *scope) Type

// exprRules is the registry of expression hooks.
var exprRules map[string]exprRule

func init() {
	exprRules = map[string]exprRule{
		"list":          ruleList,
		"record":        ruleRecord,
		"sym":           ruleSym,
		"field":         ruleField,
		"fmt":           ruleFmt,
		"match":         ruleMatch,
		"next-id":       ruleNextID,
		"equality":      ruleEquality,
		"mutation-path": ruleMutation,
	}
}

// expr infers (and, where an expected type is known, checks against) the
// type of an expression and records it.
func (c *checker) expr(id ir.NodeID, expected Type, sc *scope) Type {
	if expected == Invalid {
		// The expected type is unknown because of an earlier mistake (or a
		// skipped declaration): do not ask for it again.
		c.noExpected++
		defer func() { c.noExpected-- }()
	}
	if IsInvalid(expected) {
		expected = nil
	}
	t := c.expr1(id, expected, sc)
	if t == nil {
		t = Invalid
	}
	c.out.Types[id] = t
	return t
}

func (c *checker) expr1(id ir.NodeID, expected Type, sc *scope) Type {
	n := c.node(id)
	switch n.Kind {
	case ir.Int:
		return Int
	case ir.Str:
		return Str
	case ir.Bool:
		return Bool
	case ir.Ident:
		return c.ident(id, expected, sc)
	case ir.List:
		if n.Head == "" {
			return Invalid
		}
		k, ok := schema.Lookup(n.Head)
		if !ok {
			return c.call(id, sc)
		}
		if k.Rule != "" {
			if rule, ok := exprRules[k.Rule]; ok {
				return rule(c, id, k, expected, sc)
			}
		}
		return c.generic(id, k, expected, sc)
	}
	return Invalid
}

// ident resolves a reference to a local, state or derived value.
func (c *checker) ident(id ir.NodeID, expected Type, sc *scope) Type {
	n := c.node(id)
	name := n.Text
	if l := sc.lookup(name); l != nil {
		c.out.Refs[id] = Ref{Kind: l.kind, Name: name, Decl: l.decl}
		return l.typ
	}
	if g := c.globals[name]; g != nil {
		switch g.kind {
		case gState:
			c.addDep(name)
			c.out.Refs[id] = Ref{Kind: RefState, Name: name, Decl: g.node}
			return g.typ
		case gDerived:
			c.addDep(name)
			c.out.Refs[id] = Ref{Kind: RefDerived, Name: name, Decl: g.node}
			return c.forceDerived(g, id)
		case gAction:
			c.report(id, diag.E0201TypeMismatch(c.src, n.Span, "a value", "action "+name,
				fmt.Sprintf("an action is invoked as (%s ...), it is not a value", name)))
			return Invalid
		}
	}
	legal := c.visibleNames(sc)
	if en, ok := expected.(*EnumType); ok {
		for _, v := range en.Variants {
			if v == name {
				c.report(id, diag.E0202Variant(c.src, n.Span, name, en.String(), legal))
				return Invalid
			}
		}
	}
	c.report(id, diag.E0202Unresolved(c.src, n.Span, "name", name, legal, closest(name, legal)))
	return Invalid
}

// call checks an invocation of a declared action.
func (c *checker) call(id ir.NodeID, sc *scope) Type {
	n := c.node(id)
	g := c.globals[n.Head]
	if g == nil || g.kind != gAction {
		// Structure only lets declared actions through; this guards trees
		// built by hand.
		for _, ch := range n.Children {
			c.expr(ch, nil, sc)
		}
		return Invalid
	}
	c.out.Calls[id] = g.node
	if g.opaque {
		for _, ch := range n.Children {
			c.expr(ch, nil, sc)
		}
		return Action
	}
	if c.curAction != "" {
		if c.calls[c.curAction] == nil {
			c.calls[c.curAction] = map[string]ir.NodeID{}
		}
		if _, seen := c.calls[c.curAction][g.name]; !seen {
			c.calls[c.curAction][g.name] = id
		}
	}
	if len(n.Children) != len(g.params) {
		c.report(id, diag.E0212ArgCount(c.src, c.label(id), g.name, len(g.params), len(n.Children)))
	}
	for i, ch := range n.Children {
		if i < len(g.params) {
			t := c.expr(ch, g.params[i].typ, sc)
			c.expectType(ch, g.params[i].typ, t)
		} else {
			c.expr(ch, nil, sc)
		}
	}
	return Action
}

// generic types a kind entirely from the table: props by their prop types,
// children by their slots' expected types, the result by Result.
func (c *checker) generic(id ir.NodeID, k *schema.KindDef, expected Type, sc *scope) Type {
	n := c.node(id)
	env := newTenv()
	env.seed(k.Result, expected)
	inner := c.checkProps(id, k, env, sc)

	roles := expandSlots(k.Children, len(n.Children))
	for i, ch := range n.Children {
		sl := k.Children[roles[i]]
		spec := sl.Accept.Type
		if spec == nil {
			spec = schema.TAny
		}
		t := c.checkSpec(ch, spec, env, inner)
		env.children[sl.Role] = t
	}
	if r := env.resolve(k.Result); r != nil {
		return r
	}
	return Invalid
}

// checkSpec checks an expression against a spec from the table, binding
// type variables on first use.
func (c *checker) checkSpec(id ir.NodeID, spec schema.TypeSpec, env *tenv, sc *scope) Type {
	if name, ok := schema.BasicName(spec); ok {
		switch name {
		case "Any":
			return c.expr(id, nil, sc)
		case "Displayable":
			t := c.expr(id, nil, sc)
			if !IsInvalid(t) && !displayable(t) {
				c.report(id, diag.E0211NotDisplayable(c.src, c.label(id), t.String()))
			}
			return t
		}
	}
	if elem, ok := schema.ListElem(spec); ok {
		if want := env.resolve(spec); want != nil {
			t := c.expr(id, want, sc)
			c.expectType(id, want, t)
			return t
		}
		t := c.expr(id, nil, sc)
		l, isList := t.(*ListType)
		if !isList {
			if !IsInvalid(t) {
				c.report(id, diag.E0201TypeMismatch(c.src, c.label(id), "a list", t.String(), ""))
			}
			return Invalid
		}
		if v, ok := schema.VarName(elem); ok && !IsInvalid(l.Elem) {
			env.vars[v] = l.Elem
		}
		return t
	}
	if v, ok := schema.VarName(spec); ok {
		if want := env.vars[v]; want != nil {
			t := c.expr(id, want, sc)
			c.expectType(id, want, t)
			return t
		}
		t := c.expr(id, nil, sc)
		if !IsInvalid(t) {
			env.vars[v] = t
		}
		return t
	}
	want := env.resolve(spec)
	t := c.expr(id, want, sc)
	if want != nil {
		c.expectType(id, want, t)
	}
	return t
}

// expectType reports E0201 if got is not want.
func (c *checker) expectType(id ir.NodeID, want, got Type) {
	if IsInvalid(want) || IsInvalid(got) || Equal(want, got) {
		return
	}
	hint := ""
	switch {
	case got == Action:
		hint = "an Action can only be used where an Action is expected, such as :on-click"
	case want == Action:
		hint = "this position runs an action: use set, push, remove, toggle, do or when, or call a declared action"
	}
	c.report(id, diag.E0201TypeMismatch(c.src, c.label(id), want.String(), got.String(), hint))
}
