package check

import (
	"strings"

	"github.com/npeters-dev/keel/internal/diag"
	"github.com/npeters-dev/keel/internal/ir"
	"github.com/npeters-dev/keel/internal/schema"
)

// ruleList types (list a b c). The element type comes from the expected
// type or, failing that, from the first item.
func ruleList(c *checker, id ir.NodeID, k *schema.KindDef, expected Type, sc *scope) Type {
	n := c.node(id)
	var elem Type
	if expected != nil {
		l, ok := expected.(*ListType)
		if !ok {
			c.report(id, diag.E0201TypeMismatch(c.src, c.label(id), expected.String(), "a list", ""))
			for _, ch := range n.Children {
				c.expr(ch, nil, sc)
			}
			return Invalid
		}
		elem = l.Elem
	}
	if len(n.Children) == 0 {
		if elem == nil {
			c.reportNeedsExpected(id, diag.E0208NeedsExpected(c.src, c.label(id), "an empty list",
				"use it where a list type is known, such as a state initializer or a typed field"))
			return Invalid
		}
		return &ListType{Elem: elem}
	}
	for _, ch := range n.Children {
		t := c.expr(ch, elem, sc)
		switch {
		case IsInvalid(elem):
			elem = t
		default:
			c.expectType(ch, elem, t)
		}
	}
	if IsInvalid(elem) {
		return Invalid
	}
	return &ListType{Elem: elem}
}

// ruleRecord types (record :field value ...) against an expected record
// type. Every field is required.
func ruleRecord(c *checker, id ir.NodeID, k *schema.KindDef, expected Type, sc *scope) Type {
	n := c.node(id)
	rec, ok := expected.(*RecordType)
	if !ok {
		if expected == nil {
			c.reportNeedsExpected(id, diag.E0208NeedsExpected(c.src, c.label(id), "a record literal",
				"use it where a record type is known, such as (push todos (record ...)) or a typed state"))
		} else {
			c.report(id, diag.E0201TypeMismatch(c.src, c.label(id), expected.String(), "a record", ""))
		}
		for _, p := range n.Props {
			c.expr(p.Value, nil, sc)
		}
		return Invalid
	}
	seen := map[string]bool{}
	for _, p := range n.Props {
		f, ok := rec.Field(p.Key)
		if !ok {
			names := rec.FieldNames()
			c.report(id, diag.E0204UnknownField(c.src, p.KeySpan, rec.String(), p.Key, names, closest(p.Key, names)))
			c.expr(p.Value, nil, sc)
			continue
		}
		seen[p.Key] = true
		t := c.expr(p.Value, f.Type, sc)
		c.expectType(p.Value, f.Type, t)
	}
	var missing []string
	for _, f := range rec.Fields {
		if !seen[f.Name] {
			missing = append(missing, f.Name)
		}
	}
	if len(missing) > 0 {
		c.report(id, diag.E0213MissingFields(c.src, c.label(id), rec.String(), missing))
	}
	return rec
}

// ruleSym types (sym name) against an expected enum.
func ruleSym(c *checker, id ir.NodeID, k *schema.KindDef, expected Type, sc *scope) Type {
	n := c.node(id)
	name := ""
	var nameNode ir.NodeID
	if len(n.Children) == 1 {
		nameNode = n.Children[0]
		name = c.node(nameNode).Text
	}
	enum, ok := expected.(*EnumType)
	if !ok {
		if expected == nil {
			c.reportNeedsExpected(id, diag.E0208NeedsExpected(c.src, c.label(id), "a symbol",
				"use it where an enum is expected, such as a state of an (Enum ...) type"))
		} else {
			c.report(id, diag.E0201TypeMismatch(c.src, c.label(id), expected.String(), "a symbol", ""))
		}
		return Invalid
	}
	if nameNode != 0 && !enum.Has(name) {
		c.report(nameNode, diag.E0206UnknownVariant(c.src, c.node(nameNode).Span, name, enum.String(), enum.Variants, closest(name, enum.Variants)))
	}
	return enum
}

// ruleField types (field record name).
func ruleField(c *checker, id ir.NodeID, k *schema.KindDef, expected Type, sc *scope) Type {
	n := c.node(id)
	if len(n.Children) != 2 {
		return Invalid
	}
	rt := c.expr(n.Children[0], nil, sc)
	nameNode := n.Children[1]
	name := c.node(nameNode).Text
	if IsInvalid(rt) {
		return Invalid
	}
	rec, ok := rt.(*RecordType)
	if !ok {
		c.report(n.Children[0], diag.E0203NotRecord(c.src, c.label(n.Children[0]), rt.String()))
		return Invalid
	}
	f, ok := rec.Field(name)
	if !ok {
		names := rec.FieldNames()
		c.report(nameNode, diag.E0204UnknownField(c.src, c.node(nameNode).Span, rec.String(), name, names, closest(name, names)))
		return Invalid
	}
	return f.Type
}

// ruleFmt types (fmt "text {} {}" args...): the number of {} must equal the
// number of arguments, and every argument must be displayable.
func ruleFmt(c *checker, id ir.NodeID, k *schema.KindDef, expected Type, sc *scope) Type {
	n := c.node(id)
	if len(n.Children) == 0 {
		return Str
	}
	format := c.node(n.Children[0])
	args := n.Children[1:]
	if format.Kind == ir.Str {
		if want := strings.Count(format.Text, "{}"); want != len(args) {
			c.report(id, diag.E0210FmtCount(c.src, c.label(id), want, len(args)))
		}
	}
	for _, a := range args {
		t := c.expr(a, nil, sc)
		if !IsInvalid(t) && !displayable(t) {
			c.report(a, diag.E0211NotDisplayable(c.src, c.label(a), t.String()))
		}
	}
	return Str
}

// ruleMatch types (match scrutinee (case (sym v) value) ...). The
// scrutinee must be an enum, every variant must be covered exactly once
// and all values must have the same type.
func ruleMatch(c *checker, id ir.NodeID, k *schema.KindDef, expected Type, sc *scope) Type {
	n := c.node(id)
	if len(n.Children) < 2 {
		return Invalid
	}
	st := c.expr(n.Children[0], nil, sc)
	enum, _ := st.(*EnumType)
	if enum == nil && !IsInvalid(st) {
		c.report(n.Children[0], diag.E0201TypeMismatch(c.src, c.label(n.Children[0]), "an enum", st.String(),
			"match selects by enum variant"))
	}

	result := expected
	seen := map[string]bool{}
	for _, cs := range n.Children[1:] {
		cn := c.node(cs)
		if len(cn.Children) != 2 {
			continue
		}
		pattern, value := cn.Children[0], cn.Children[1]
		if pn := c.node(pattern); pn.Kind == ir.List && len(pn.Children) == 1 {
			variant := c.node(pn.Children[0])
			if enum != nil {
				switch {
				case !enum.Has(variant.Text):
					c.report(pn.Children[0], diag.E0206UnknownVariant(c.src, variant.Span, variant.Text, enum.String(), enum.Variants, closest(variant.Text, enum.Variants)))
				case seen[variant.Text]:
					c.report(pattern, diag.E0215DuplicateCase(c.src, c.label(pattern), variant.Text))
				default:
					seen[variant.Text] = true
				}
				c.out.Types[pattern] = enum
			}
		}
		vt := c.expr(value, result, sc)
		if IsInvalid(result) {
			result = vt
		} else {
			c.expectType(value, result, vt)
		}
	}
	if enum != nil {
		var missing []string
		for _, v := range enum.Variants {
			if !seen[v] {
				missing = append(missing, v)
			}
		}
		if len(missing) > 0 {
			c.report(id, diag.E0205NonExhaustive(c.src, c.label(id), missing))
		}
	}
	if IsInvalid(result) {
		return Invalid
	}
	return result
}

// ruleNextID types (next-id list): the list must hold records with an Int
// id field.
func ruleNextID(c *checker, id ir.NodeID, k *schema.KindDef, expected Type, sc *scope) Type {
	n := c.node(id)
	if len(n.Children) != 1 {
		return Int
	}
	t := c.expr(n.Children[0], nil, sc)
	switch l := t.(type) {
	case *ListType:
		c.requireKeyField(n.Children[0], l.Elem, "id", "next-id computes the next id from an Int id field")
	default:
		if !IsInvalid(t) {
			c.report(n.Children[0], diag.E0201TypeMismatch(c.src, c.label(n.Children[0]), "a list", t.String(), ""))
		}
	}
	return Int
}

// requireKeyField reports E0406 unless t is a record with an Int or Str
// field of the given name. It reports whether the field is present.
func (c *checker) requireKeyField(at ir.NodeID, t Type, field, why string) bool {
	if IsInvalid(t) {
		return true
	}
	rec, ok := t.(*RecordType)
	if !ok {
		c.report(at, diag.E0406NoKeyField(c.src, c.label(at), t.String(), field, why))
		return false
	}
	f, ok := rec.Field(field)
	if !ok || (f.Type != Int && f.Type != Str) {
		c.report(at, diag.E0406NoKeyField(c.src, c.label(at), rec.String(), field, why+"; it must be an Int or Str field"))
		return false
	}
	return true
}

// ruleEquality types (= a b) and (!= a b): both sides have the same type,
// and actions cannot be compared.
func ruleEquality(c *checker, id ir.NodeID, k *schema.KindDef, expected Type, sc *scope) Type {
	n := c.node(id)
	if len(n.Children) != 2 {
		return Bool
	}
	a := c.expr(n.Children[0], nil, sc)
	b := c.expr(n.Children[1], a, sc)
	c.expectType(n.Children[1], a, b)
	if a == Action {
		c.report(id, diag.E0201TypeMismatch(c.src, c.label(id), "a value", "Action", "actions cannot be compared"))
	}
	return Bool
}
