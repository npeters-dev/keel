package check

import (
	"sort"

	"github.com/npeters-dev/keel/internal/diag"
	"github.com/npeters-dev/keel/internal/ir"
	"github.com/npeters-dev/keel/internal/schema"
)

var builtinTypeNames = []string{"Int", "Str", "Bool"}

// reservedTypeNames cannot be declared: the basic types, Action and the
// type constructors.
var reservedTypeNames = map[string]bool{
	"Int": true, "Str": true, "Bool": true, "Action": true,
	"List": true, "Record": true, "Enum": true,
}

// declareTypes collects `type` declarations and resolves them, reporting
// problems in their definitions once.
func (c *checker) declareTypes() {
	for _, r := range c.t.Roots {
		n := c.node(r)
		if n.Kind != ir.List || n.Head != "type" || (len(n.Children) == 0 && !c.tainted(r)) {
			continue
		}
		name, nameNode, ok := c.propIdent(n, "name")
		if !ok {
			continue
		}
		if c.tainted(r) {
			if _, dup := c.types[name]; !dup && !reservedTypeNames[name] {
				c.types[name] = &typeEntry{node: r, typ: Invalid}
				c.typeOrder = append(c.typeOrder, name)
			}
			continue
		}
		if reservedTypeNames[name] {
			c.report(nameNode, diag.E0110ReservedName(c.src, c.node(nameNode).Span, "type", name))
			continue
		}
		if _, dup := c.types[name]; dup {
			continue // reported by the structure pass
		}
		c.types[name] = &typeEntry{node: r, def: n.Children[0]}
		c.typeOrder = append(c.typeOrder, name)
	}
	for _, name := range c.typeOrder {
		c.namedType(name)
	}
}

// namedType resolves a declared type. Records and enums are created before
// their fields are resolved, so a record may refer to itself.
func (c *checker) namedType(name string) Type {
	e := c.types[name]
	if e == nil {
		return nil
	}
	if e.typ != nil {
		return e.typ
	}
	if e.busy {
		return nil
	}
	def := c.node(e.def)
	switch {
	case def.Kind == ir.List && def.Head == "Record":
		r := &RecordType{Name: name}
		e.typ = r
		c.fillRecord(r, def)
	case def.Kind == ir.List && def.Head == "Enum":
		e.typ = &EnumType{Name: name, Variants: c.variants(def)}
	default:
		e.busy = true
		e.typ = c.resolveType(e.def)
		e.busy = false
	}
	return e.typ
}

func (c *checker) variants(def *ir.Node) []string {
	var out []string
	for _, ch := range def.Children {
		if cn := c.node(ch); cn.Kind == ir.Ident {
			out = append(out, cn.Text)
		}
	}
	return out
}

func (c *checker) fillRecord(r *RecordType, def *ir.Node) {
	for _, p := range def.Props {
		r.Fields = append(r.Fields, Field{Name: p.Key, Type: c.resolveType(p.Value)})
	}
}

func (c *checker) typeNames() []string {
	out := append([]string(nil), builtinTypeNames...)
	out = append(out, c.typeOrder...)
	return out
}

// resolveType turns a type expression into a Type.
func (c *checker) resolveType(id ir.NodeID) Type {
	n := c.node(id)
	switch {
	case n.Kind == ir.Ident:
		switch n.Text {
		case "Int":
			return Int
		case "Str":
			return Str
		case "Bool":
			return Bool
		}
		if e := c.types[n.Text]; e != nil {
			if t := c.namedType(n.Text); t != nil {
				return t
			}
			c.report(id, diag.E0202Unresolved(c.src, n.Span, "type", n.Text+" (it refers to itself)", c.typeNames(), ""))
			return Invalid
		}
		legal := c.typeNames()
		c.report(id, diag.E0202Unresolved(c.src, n.Span, "type", n.Text, legal, closest(n.Text, legal)))
		return Invalid
	case n.Kind == ir.List && n.Head == "List" && len(n.Children) == 1:
		return &ListType{Elem: c.resolveType(n.Children[0])}
	case n.Kind == ir.List && n.Head == "Record":
		r := &RecordType{}
		c.fillRecord(r, n)
		return r
	case n.Kind == ir.List && n.Head == "Enum":
		return &EnumType{Variants: c.variants(n)}
	}
	return Invalid
}

// declareGlobals collects the states, derived values and actions of the App.
func (c *checker) declareGlobals(app ir.NodeID) {
	for _, id := range c.node(app).Children {
		n := c.node(id)
		k, ok := schema.Lookup(n.Head)
		if n.Kind != ir.List || !ok || k.Declares == nil || k.Declares.Space != schema.SpaceValue {
			continue
		}
		name, _, ok := c.propIdent(n, k.Declares.NameProp)
		if !ok {
			continue
		}
		if _, dup := c.globals[name]; dup {
			continue // reported by the structure pass
		}
		g := &global{name: name, node: id}
		if c.tainted(id) {
			g.opaque, g.typ, g.phase = true, Invalid, 2
			switch {
			case k.Declares.Callable:
				g.kind = gAction
			default:
				if _, isProp := schema.OfPropName(k.Declares.Type); isProp {
					g.kind = gState
				} else {
					g.kind = gDerived
				}
			}
			c.globals[name] = g
			c.order = append(c.order, name)
			continue
		}
		switch {
		case k.Declares.Callable:
			g.kind = gAction
			c.declareAction(g, n)
		default:
			if prop, isProp := schema.OfPropName(k.Declares.Type); isProp {
				g.kind = gState
				g.typ = Invalid
				if tv, ok := n.Prop(prop); ok {
					g.typ = c.resolveType(tv)
				}
			} else {
				g.kind = gDerived
				if len(n.Children) > 0 {
					g.value = n.Children[0]
				}
			}
		}
		c.globals[name] = g
		c.order = append(c.order, name)
	}
}

func (c *checker) declareAction(g *global, n *ir.Node) {
	for i, ch := range n.Children {
		cn := c.node(ch)
		if cn.Kind == ir.List && cn.Head == "param" {
			p := paramInfo{typ: Invalid, node: ch}
			if name, _, ok := c.propIdent(cn, "name"); ok {
				p.name = name
			}
			if tv, ok := cn.Prop("type"); ok {
				p.typ = c.resolveType(tv)
			}
			g.params = append(g.params, p)
			continue
		}
		if i == len(n.Children)-1 {
			g.body = ch
		}
	}
}

// checkStates checks each state's initial value: it must have the declared
// type and be a constant.
func (c *checker) checkStates() {
	for _, name := range c.order {
		g := c.globals[name]
		if g.kind != gState || g.opaque {
			continue
		}
		init, ok := c.node(g.node).Prop("init")
		if !ok {
			continue
		}
		t := c.expr(init, g.typ, nil)
		c.expectType(init, g.typ, t)
		c.requireConst(init, "a state's initial value")
	}
}

// forceDerived infers the type of a derived value, once. ref is the node
// that referred to it, used to place a cycle diagnostic.
func (c *checker) forceDerived(g *global, ref ir.NodeID) Type {
	switch g.phase {
	case 2:
		return g.typ
	case 1:
		i := 0
		for c.derivedStack[i] != g.name {
			i++
		}
		chain := append(append([]string(nil), c.derivedStack[i:]...), g.name)
		at := ref
		if at == 0 {
			at = g.node
		}
		c.report(at, diag.E0404CycleDerived(c.src, c.label(at), chain))
		return Invalid
	}
	g.phase = 1
	g.typ = Invalid
	c.derivedStack = append(c.derivedStack, g.name)
	saved := c.deps
	c.deps = map[string]bool{}

	if g.value != 0 {
		t := c.expr(g.value, nil, nil)
		if t == Action {
			c.report(g.value, diag.E0201TypeMismatch(c.src, c.label(g.value), "a value", "Action",
				"a derived value cannot be an Action; put it in an action instead"))
			t = Invalid
		}
		g.typ = t
		c.out.Deps[g.value] = sortedKeys(c.deps)
	}
	c.derivedDeps[g.name] = c.deps
	c.deps = saved
	c.derivedStack = c.derivedStack[:len(c.derivedStack)-1]
	g.phase = 2
	return g.typ
}

// checkActions checks every action body in a scope of its parameters.
func (c *checker) checkActions() {
	for _, name := range c.order {
		g := c.globals[name]
		if g.kind != gAction || g.body == 0 {
			continue
		}
		sc := (&scope{}).child()
		for _, p := range g.params {
			if p.name != "" {
				sc.bind(p.name, &local{kind: RefParam, typ: p.typ, decl: p.node})
			}
		}
		c.curAction = g.name
		t := c.expr(g.body, Action, sc)
		c.expectType(g.body, Action, t)
		c.curAction = ""
	}
}

// requireConst reports E0207 unless the expression is a constant: an
// atom, or a list, record or symbol built only from constants.
func (c *checker) requireConst(id ir.NodeID, what string) {
	c.requireConstOf(id, what, "a literal, (list ...), (record ...) or (sym ...) of literals")
}

// requireConstOf is requireConst with a description of the expected literal.
func (c *checker) requireConstOf(id ir.NodeID, what, expected string) {
	if !c.isConst(id) {
		c.report(id, diag.E0207LiteralRequired(c.src, c.label(id), what, expected))
	}
}

func (c *checker) isConst(id ir.NodeID) bool {
	n := c.node(id)
	switch n.Kind {
	case ir.Int, ir.Str, ir.Bool:
		return true
	case ir.List:
		switch n.Head {
		case "list", "record", "sym":
			for _, p := range n.Props {
				if !c.isConst(p.Value) {
					return false
				}
			}
			for _, ch := range n.Children {
				if cn := c.node(ch); cn.Kind != ir.Ident || n.Head != "sym" {
					if !c.isConst(ch) {
						return false
					}
				}
			}
			return true
		}
	}
	return false
}

var _ = sort.Strings
