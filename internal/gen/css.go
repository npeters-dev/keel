package gen

import (
	_ "embed"
	"fmt"
	"sort"
	"strings"

	"github.com/npeters-dev/keel/internal/ir"
	"github.com/npeters-dev/keel/internal/schema"
)

//go:embed base.css
var baseCSS string

// flexValues maps the symbols of align and justify to CSS values.
var flexValues = map[string]string{"start": "flex-start", "end": "flex-end", "between": "space-between"}

// styleClass returns the atomic class for a style prop value and records
// its rule. It returns "" when the prop contributes no class (a false
// Bool). Values are literals, which the checker has validated against the
// theme.
func (g *generator) styleClass(pd schema.PropDef, value ir.NodeID) string {
	vn := g.t.Node(value)
	switch t := pd.Type.(type) {
	case schema.Token:
		var key schema.TokenKey
		switch {
		case vn.Kind == ir.Int:
			key = schema.IntKey(vn.Int)
		case vn.Kind == ir.List && vn.Head == "sym":
			key = schema.SymKey(g.variant(value))
		default:
			g.unsupported(value, "a style value that is not a literal")
			return ""
		}
		for _, cat := range t.Categories {
			if _, ok := g.th.Resolve(cat, key); ok {
				class := pd.Class + "-" + key.String()
				g.css[class] = fmt.Sprintf(".%s{%s:var(--%s-%s)}", class, pd.CSS, cat, key.String())
				return class
			}
		}
		g.unsupported(value, "a token that is not in the theme")
	case schema.OneOf:
		if vn.Kind == ir.List && vn.Head == "sym" {
			name := g.variant(value)
			css := name
			if v, ok := flexValues[name]; ok {
				css = v
			}
			class := pd.Class + "-" + name
			g.css[class] = fmt.Sprintf(".%s{%s:%s}", class, pd.CSS, css)
			return class
		}
	case schema.Value:
		if vn.Kind == ir.Bool && pd.CSSTrue != "" {
			if !vn.Bool {
				return ""
			}
			g.css[pd.Class] = fmt.Sprintf(".%s{%s:%s}", pd.Class, pd.CSS, pd.CSSTrue)
			return pd.Class
		}
	}
	return ""
}

// stylesheet assembles app.css: the theme's custom properties, the base
// stylesheet for the primitives and the atomic classes that are used,
// sorted by class name.
func (g *generator) stylesheet() string {
	var b strings.Builder
	fmt.Fprintf(&b, ":root[data-theme=%q]{\n", g.th.Name())
	for _, v := range g.th.CSSVars() {
		fmt.Fprintf(&b, "%s:%s;\n", v.Name, v.Value)
	}
	b.WriteString("}\n")
	b.WriteString(baseCSS)
	classes := make([]string, 0, len(g.css))
	for c := range g.css {
		classes = append(classes, c)
	}
	sort.Strings(classes)
	for _, c := range classes {
		b.WriteString(g.css[c])
		b.WriteString("\n")
	}
	return b.String()
}
