// Package gen turns a checked tree into a web page: index.html, app.css
// and app.js. The output is deterministic. HTML is built from templates by
// the page's script, atomic CSS is generated from style tokens, and the
// script is the embedded runtime plus the compiled state, derived values,
// actions, handlers and bindings.
package gen

import (
	"fmt"
	"html"
	"sort"
	"strings"

	"github.com/npeters-dev/keel/internal/check"
	"github.com/npeters-dev/keel/internal/ir"
	"github.com/npeters-dev/keel/internal/path"
	"github.com/npeters-dev/keel/internal/runtime"
	"github.com/npeters-dev/keel/internal/schema"
	"github.com/npeters-dev/keel/internal/theme"
)

// Output is the generated page.
type Output struct {
	HTML []byte // index.html
	CSS  []byte // app.css
	JS   []byte // app.js
}

// UnsupportedError reports parts of a valid program that code generation
// cannot compile yet.
type UnsupportedError struct{ Items []string }

func (e *UnsupportedError) Error() string {
	return "code generation does not support yet: " + strings.Join(e.Items, "; ")
}

type generator struct {
	typed *check.Typed
	t     *ir.Tree
	th    *theme.Theme

	title  string
	states map[string]bool
	derivs map[string]bool

	css      map[string]string // atomic class -> rule
	tmpls    []*tmpl
	handlers []string
	events   map[string]bool
	errs     []string

	// hctx is set while a handler body is compiled: references to a For
	// row there read the row from the DOM (rowOf) instead of a closure.
	hctx *handlerCtx
}

// handlerCtx collects the rows a handler body refers to.
type handlerCtx struct {
	rows map[ir.NodeID]bool
}

// Generate compiles a checked program. The tree must have passed
// check.Check without errors.
func Generate(typed *check.Typed, th *theme.Theme) (*Output, error) {
	g := &generator{
		typed: typed, t: typed.Tree, th: th,
		title:  "Keel app",
		states: map[string]bool{}, derivs: map[string]bool{},
		css: map[string]string{}, events: map[string]bool{},
	}
	var app ir.NodeID
	for _, r := range g.t.Roots {
		if n := g.t.Node(r); n.Kind == ir.List && n.Head == "App" {
			app = r
		}
	}
	if app == 0 {
		return nil, fmt.Errorf("gen: no App in the program")
	}

	js := g.program(app)
	if len(g.errs) > 0 {
		return nil, &UnsupportedError{Items: g.errs}
	}
	return &Output{
		HTML: []byte(g.document()),
		CSS:  []byte(g.stylesheet()),
		JS:   []byte(js),
	}, nil
}

func (g *generator) unsupported(id ir.NodeID, what string) {
	where := ""
	if id != 0 {
		where = " at " + path.Of(g.t, id)
	}
	g.errs = append(g.errs, what+where)
}

// handler compiles a handler body and registers it. Handlers are
// delegated: they get the element that carries the attribute, and rows of
// enclosing Fors are found from it.
func (g *generator) handler(body func() string) int {
	saved := g.hctx
	g.hctx = &handlerCtx{rows: map[ir.NodeID]bool{}}
	code := body()
	ids := make([]int, 0, len(g.hctx.rows))
	for id := range g.hctx.rows {
		ids = append(ids, int(id))
	}
	sort.Ints(ids)
	var pre strings.Builder
	for _, id := range ids {
		fmt.Fprintf(&pre, "const row%d = rowOf(el, %d);\n", id, id)
	}
	g.hctx = saved
	g.handlers = append(g.handlers, pre.String()+code)
	return len(g.handlers) - 1
}

// rowDeps lists the row signals an expression reads: bindings inside a row
// subscribe to the row's item, which changes when the row's data does.
func (g *generator) rowDeps(root ir.NodeID) []string {
	seen := map[ir.NodeID]bool{}
	g.t.Walk(root, func(n *ir.Node) {
		if n.Kind != ir.Ident {
			return
		}
		if r, ok := g.typed.Refs[n.ID]; ok && r.Kind == check.RefLocal && g.t.Node(r.Decl).Head == "For" {
			seen[r.Decl] = true
		}
	})
	ids := make([]int, 0, len(seen))
	for id := range seen {
		ids = append(ids, int(id))
	}
	sort.Ints(ids)
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = fmt.Sprintf("row%d.item", id)
	}
	return out
}

// depSignals lists the signals an expression root reads, as JavaScript
// variables, for subscription.
func (g *generator) depSignals(root ir.NodeID) []string {
	var out []string
	for _, name := range g.typed.Deps[root] {
		if g.derivs[name] {
			out = append(out, mangle("d_", name))
		} else {
			out = append(out, mangle("s_", name))
		}
	}
	return out
}

// program compiles the App and returns app.js.
func (g *generator) program(app ir.NodeID) string {
	an := g.t.Node(app)
	if v, ok := an.Prop("title"); ok && g.t.Node(v).Kind == ir.Str {
		g.title = g.t.Node(v).Text
	}

	var states, actions []string
	derived := map[string]ir.NodeID{}
	var uiRoot ir.NodeID
	for _, c := range an.Children {
		cn := g.t.Node(c)
		k, ok := schema.Lookup(cn.Head)
		if cn.Kind != ir.List || !ok {
			continue
		}
		switch {
		case k.Class == schema.ClassUI:
			uiRoot = c
		case k.Declares != nil && k.Declares.Space == schema.SpaceValue:
			nameID, _ := cn.Prop(k.Declares.NameProp)
			name := g.t.Node(nameID).Text
			switch {
			case k.Declares.Callable:
				actions = append(actions, g.action(c, cn, name))
			case isStateDecl(k):
				g.states[name] = true
				init, _ := cn.Prop("init")
				states = append(states, fmt.Sprintf("const %s = sig(%s);", mangle("s_", name), g.expr(init)))
			default:
				g.derivs[name] = true
				derived[name] = c
			}
		}
	}

	var b strings.Builder
	b.WriteString("\"use strict\";\n(() => {\n// ---- runtime ----\n")
	b.WriteString(runtime.Source)
	if len(states) > 0 {
		b.WriteString("// ---- state ----\n" + strings.Join(states, "\n") + "\n")
	}
	if len(derived) > 0 {
		b.WriteString("// ---- derived ----\n")
		var links []string
		for _, name := range g.typed.DerivedOrder {
			decl, ok := derived[name]
			if !ok {
				continue
			}
			value := g.t.Node(decl).Children[0]
			fmt.Fprintf(&b, "const %s = drv(() => %s);\n", mangle("d_", name), g.expr(value))
			for _, dep := range g.depSignals(value) {
				links = append(links, fmt.Sprintf("link(%s, %s);", dep, mangle("d_", name)))
			}
		}
		b.WriteString(strings.Join(links, "\n") + "\n")
	}
	if len(actions) > 0 {
		b.WriteString("// ---- actions ----\n" + strings.Join(actions, "\n") + "\n")
	}

	// UI: the templates, and with them the handlers and bindings.
	var top *tmpl
	if uiRoot != 0 {
		top = g.newTemplate()
		g.ui(top, uiRoot, []int{0})
	}
	if len(g.handlers) > 0 {
		b.WriteString("// ---- handlers ----\nconst H = [\n")
		for _, h := range g.handlers {
			b.WriteString("(el) => {\n" + h + "\n},\n")
		}
		b.WriteString("];\n")
	}
	b.WriteString("// ---- view ----\nconst app = document.getElementById(\"app\");\n")
	if top != nil {
		b.WriteString(top.mount())
		b.WriteString("app.appendChild(" + top.root() + ");\n")
	}
	events := make([]string, 0, len(g.events))
	for ev := range g.events {
		events = append(events, ev)
	}
	sort.Strings(events)
	for _, ev := range events {
		fmt.Fprintf(&b, "on(app, %s, H);\n", jsString(ev))
	}
	b.WriteString("})();\n")
	return b.String()
}

func isStateDecl(k *schema.KindDef) bool {
	_, ok := schema.OfPropName(k.Declares.Type)
	return ok
}

func (g *generator) newTemplate() *tmpl {
	t := &tmpl{id: len(g.tmpls), nodes: map[string]string{}}
	g.tmpls = append(g.tmpls, t)
	return t
}

// action compiles an action declaration to a function.
func (g *generator) action(id ir.NodeID, n *ir.Node, name string) string {
	var params []string
	var body ir.NodeID
	for i, c := range n.Children {
		cn := g.t.Node(c)
		if cn.Kind == ir.List && cn.Head == "param" {
			pn, _ := cn.Prop("name")
			params = append(params, mangle("p_", g.t.Node(pn).Text))
		} else if i == len(n.Children)-1 {
			body = c
		}
	}
	return fmt.Sprintf("function %s(%s) {\n%s\n}", mangle("a_", name), strings.Join(params, ", "), g.stmt(body))
}

// document returns index.html.
func (g *generator) document() string {
	var b strings.Builder
	b.WriteString("<!doctype html>\n")
	fmt.Fprintf(&b, "<html lang=\"en\" data-theme=%q>\n<head>\n", g.th.Name())
	b.WriteString("<meta charset=\"utf-8\">\n<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">\n")
	fmt.Fprintf(&b, "<title>%s</title>\n", html.EscapeString(g.title))
	b.WriteString("<link rel=\"stylesheet\" href=\"app.css\">\n</head>\n<body>\n<div id=\"app\"></div>\n")
	for _, t := range g.tmpls {
		fmt.Fprintf(&b, "<template id=%q>%s</template>\n", t.name(), t.html.String())
	}
	b.WriteString("<script src=\"app.js\"></script>\n</body>\n</html>\n")
	return b.String()
}
