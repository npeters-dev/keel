package check

import (
	"fmt"

	"github.com/npeters-dev/keel/internal/diag"
	"github.com/npeters-dev/keel/internal/ir"
	"github.com/npeters-dev/keel/internal/schema"
)

// checkProps checks every prop of a node against its prop type and
// returns the scope for the node's children, extended with the names the
// node binds (:as). Props that other props depend on (the list a name
// iterates over, the type an initial value must have) are checked first,
// so their types are known; the names bound by the node are visible only
// to the props checked after them.
func (c *checker) checkProps(id ir.NodeID, k *schema.KindDef, env *tenv, sc *scope) *scope {
	return c.checkPropsAt(id, k, env, sc, false)
}

// checkPropsAt is checkProps; roots makes each prop value the root of its
// own dependency set (UI nodes).
func (c *checker) checkPropsAt(id ir.NodeID, k *schema.KindDef, env *tenv, sc *scope, roots bool) *scope {
	n := c.node(id)

	early := map[string]bool{}
	note := func(spec schema.TypeSpec) {
		if spec == nil {
			return
		}
		if p, ok := schema.ElemOfProp(spec); ok {
			early[p] = true
		}
		if p, ok := schema.OfPropName(spec); ok {
			early[p] = true
		}
	}
	for _, b := range k.Binds {
		note(b.Type)
	}
	for _, pd := range k.AllProps() {
		switch t := pd.Type.(type) {
		case schema.Value:
			note(t.T)
		case schema.Path:
			note(t.T)
		}
	}

	for _, p := range n.Props {
		if early[p.Key] {
			c.checkProp(id, k, p, env, sc, roots)
		}
	}
	inner := sc.child()
	for _, b := range k.Binds {
		if name, _, ok := c.propIdent(n, b.Prop); ok {
			t := env.resolve(b.Type)
			if t == nil {
				t = Invalid
			}
			inner.bind(name, &local{kind: RefLocal, typ: t, decl: id})
		}
	}
	for _, p := range n.Props {
		if !early[p.Key] {
			c.checkProp(id, k, p, env, inner, roots)
		}
	}
	return inner
}

func (c *checker) checkProp(id ir.NodeID, k *schema.KindDef, p ir.Prop, env *tenv, sc *scope, root bool) {
	if c.tainted(p.Value) {
		return // already reported by the structure pass
	}
	pd, ok := k.Prop(p.Key)
	var pt schema.PropType
	switch {
	case ok:
		pt = pd.Type
	case k.OpenProps != nil:
		pt = k.OpenProps
	default:
		return
	}
	run := func() { c.propValue(k, pd, pt, p, env, sc) }
	if _, isHandler := pt.(schema.Handler); root && !isHandler {
		c.withDeps(p.Value, run)
	} else {
		run()
	}
}

// withDeps runs f collecting the states and derived values it reads as the
// dependencies of the expression rooted at id.
func (c *checker) withDeps(id ir.NodeID, f func()) {
	saved := c.deps
	c.deps = map[string]bool{}
	f()
	if len(c.deps) > 0 {
		c.out.Deps[id] = sortedKeys(c.deps)
	}
	c.deps = saved
}

func (c *checker) propValue(k *schema.KindDef, pd schema.PropDef, pt schema.PropType, p ir.Prop, env *tenv, sc *scope) {
	where := fmt.Sprintf("prop :%s of %s", p.Key, k.Head)
	switch t := pt.(type) {
	case schema.Value:
		if t.Const && !c.isConst(p.Value) {
			// "must be a literal" is the useful message; a type mismatch on
			// top of it would only repeat the mistake.
			env.props[p.Key] = c.expr(p.Value, nil, sc)
			expected := "a literal"
			if ty := env.resolve(t.T); ty != nil {
				expected = "a " + ty.String() + " literal"
			}
			c.requireConstOf(p.Value, where, expected)
			return
		}
		env.props[p.Key] = c.checkSpec(p.Value, t.T, env, sc)
	case schema.Name:
		// a declared name, nothing to resolve
	case schema.TypeExpr:
		env.props[p.Key] = c.resolveType(p.Value)
	case schema.Token:
		c.tokenProp(where, t, p.Value)
	case schema.Handler:
		ty := c.expr(p.Value, Action, sc)
		c.expectType(p.Value, Action, ty)
	case schema.Path:
		want := env.resolve(t.T)
		ty := c.pathCheck(p.Value, sc, t.Writable)
		if want != nil {
			c.expectType(p.Value, want, ty)
		}
		env.props[p.Key] = ty
	case schema.OneOf:
		c.oneOfProp(where, t, p.Value)
	case schema.IntRange:
		c.intRangeProp(where, t, p.Value)
	}
}

// symbolName reads (sym name).
func (c *checker) symbolName(id ir.NodeID) (string, ir.NodeID, bool) {
	n := c.node(id)
	if n.Kind == ir.List && n.Head == "sym" && len(n.Children) == 1 {
		if cn := c.node(n.Children[0]); cn.Kind == ir.Ident {
			return cn.Text, n.Children[0], true
		}
	}
	return "", 0, false
}

func describeValue(n *ir.Node) string {
	switch n.Kind {
	case ir.Int:
		return fmt.Sprintf("the Int %d", n.Int)
	case ir.Str:
		return fmt.Sprintf("the string %q", n.Text)
	case ir.Bool:
		return fmt.Sprintf("the Bool %t", n.Bool)
	case ir.Ident:
		return "the name " + n.Text
	case ir.List:
		return "an expression (" + n.Head + " ...)"
	}
	return "a value"
}

// oneOfProp checks a value that must be (sym name) from a closed set.
func (c *checker) oneOfProp(where string, t schema.OneOf, id ir.NodeID) {
	n := c.node(id)
	if name, nameNode, ok := c.symbolName(id); ok {
		if !contains(t.Values, name) {
			c.report(nameNode, diag.E0206UnknownVariant(c.src, c.node(nameNode).Span, name, where, t.Values, closest(name, t.Values)))
		}
		return
	}
	if n.Kind == ir.Ident {
		c.report(id, diag.E0302BareSymbol(c.src, n.Span, n.Text, where))
		return
	}
	c.report(id, diag.E0302WrongForm(c.src, c.label(id), where, "(sym name) with name one of "+fmt.Sprint(t.Values), describeValue(n)))
}

// intRangeProp checks a value that must be an Int literal in a range.
func (c *checker) intRangeProp(where string, t schema.IntRange, id ir.NodeID) {
	n := c.node(id)
	if n.Kind != ir.Int {
		c.report(id, diag.E0207LiteralRequired(c.src, c.label(id), where, fmt.Sprintf("an integer from %d to %d", t.Lo, t.Hi)))
		return
	}
	if n.Int < int64(t.Lo) || n.Int > int64(t.Hi) {
		c.report(id, diag.E0201TypeMismatch(c.src, n.Span, fmt.Sprintf("an integer from %d to %d", t.Lo, t.Hi), fmt.Sprintf("%d", n.Int), ""))
	}
}

// tokenProp checks a style token: an Int step or (sym name), which must be
// a key of one of the prop's categories in the theme's scale.
func (c *checker) tokenProp(where string, t schema.Token, id ir.NodeID) {
	n := c.node(id)
	var intCats, symCats []string
	for _, name := range t.Categories {
		if cat, ok := schema.CategoryByName(name); ok {
			if cat.Keys == schema.KeysInt {
				intCats = append(intCats, name)
			} else {
				symCats = append(symCats, name)
			}
		}
	}

	switch {
	case n.Kind == ir.Int:
		if len(intCats) == 0 {
			c.report(id, diag.E0302WrongForm(c.src, n.Span, where, "a symbol such as (sym name)", describeValue(n)))
			return
		}
		c.lookupToken(id, n.Span, schema.IntKey(n.Int), intCats)
	case n.Kind == ir.Ident:
		if len(symCats) > 0 && c.scaleHas(symCats, schema.SymKey(n.Text)) {
			c.report(id, diag.E0302BareSymbol(c.src, n.Span, n.Text, where))
			return
		}
		c.report(id, diag.E0207LiteralRequired(c.src, n.Span, where, "an Int step or (sym name)"))
	default:
		if name, nameNode, ok := c.symbolName(id); ok {
			if len(symCats) == 0 {
				c.report(id, diag.E0302WrongForm(c.src, c.label(id), where, "an Int step", "a symbol"))
				return
			}
			c.lookupToken(nameNode, n.Span, schema.SymKey(name), symCats)
			return
		}
		c.report(id, diag.E0207LiteralRequired(c.src, c.label(id), where, "an Int step or (sym name); style values are literals"))
	}
}

func (c *checker) scaleHas(cats []string, key schema.TokenKey) bool {
	if c.sc == nil {
		return false
	}
	for _, cat := range cats {
		if _, ok := c.sc.Resolve(cat, key); ok {
			return true
		}
	}
	return false
}

// lookupToken reports E0301 unless key exists in one of the categories.
func (c *checker) lookupToken(at ir.NodeID, whole ir.Span, key schema.TokenKey, cats []string) {
	if c.sc == nil || c.scaleHas(cats, key) {
		return
	}
	var legal, names []string
	for _, cat := range cats {
		for _, k := range c.sc.Keys(cat) {
			legal = append(legal, k.Source())
			names = append(names, k.String())
		}
	}
	suggest := ""
	if key.IsSym {
		if s := closest(key.Sym, names); s != "" {
			suggest = "(sym " + s + ")"
		}
	}
	c.report(at, diag.E0301TokenNotInScale(c.src, whole, key.Source(), cats, legal, suggest))
}
