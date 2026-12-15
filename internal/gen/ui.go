package gen

import (
	"fmt"
	"html"
	"sort"
	"strings"

	"github.com/npeters-dev/keel/internal/ir"
	"github.com/npeters-dev/keel/internal/path"
	"github.com/npeters-dev/keel/internal/schema"
)

// tmpl is one HTML template and the code that wires its nodes.
type tmpl struct {
	id    int
	html  strings.Builder
	decls []string          // const nN = rN.childNodes[..]...
	binds []string          // bindings run when the template is mounted
	nodes map[string]string // child-index path -> variable
}

func (t *tmpl) name() string { return fmt.Sprintf("t%d", t.id) }
func (t *tmpl) root() string { return fmt.Sprintf("r%d", t.id) }

// ref returns a variable for the node at the given child-index path from
// the template root, declaring it on first use.
func (t *tmpl) ref(p []int) string {
	var b strings.Builder
	b.WriteString(t.root())
	for _, i := range p {
		fmt.Fprintf(&b, ".childNodes[%d]", i)
	}
	key := b.String()
	if v, ok := t.nodes[key]; ok {
		return v
	}
	v := fmt.Sprintf("n%d", len(t.nodes))
	t.nodes[key] = v
	t.decls = append(t.decls, fmt.Sprintf("const %s = %s;", v, key))
	return v
}

// emitCtx is the context of one UI node being emitted.
type emitCtx struct {
	g    *generator
	t    *tmpl
	id   ir.NodeID
	n    *ir.Node
	k    *schema.KindDef
	path []int // child-index path of this node's element in the template
}

type emitFunc func(e *emitCtx)

// emitters are the hooks named by KindDef.Emit.
var emitters map[string]emitFunc

func init() {
	emitters = map[string]emitFunc{
		"heading":     emitHeading,
		"app":         notNested,
		"icon-button": notYet,
		"input":       notYet,
		"checkbox":    notYet,
		"if":          notYet,
		"for":         notYet,
	}
}

// MissingEmitters lists the Emit hooks the schema names that have no
// entry. A test requires it to be empty.
func MissingEmitters() []string {
	seen := map[string]bool{}
	var missing []string
	for _, k := range schema.All() {
		if k.Emit == "" || seen[k.Emit] {
			continue
		}
		seen[k.Emit] = true
		if _, ok := emitters[k.Emit]; !ok {
			missing = append(missing, k.Emit)
		}
	}
	sort.Strings(missing)
	return missing
}

func notYet(e *emitCtx) {
	e.g.unsupported(e.id, e.n.Head+" is not supported by code generation yet")
}

func notNested(e *emitCtx) { e.g.unsupported(e.id, "App cannot be nested") }

// ui emits a UI node into a template at the given path.
func (g *generator) ui(t *tmpl, id ir.NodeID, p []int) {
	n := g.t.Node(id)
	k, ok := schema.Lookup(n.Head)
	if !ok || k.Class != schema.ClassUI {
		g.unsupported(id, "the node "+n.Head)
		return
	}
	e := &emitCtx{g: g, t: t, id: id, n: n, k: k, path: p}
	switch {
	case k.Emit != "":
		emit, ok := emitters[k.Emit]
		if !ok {
			g.unsupported(id, "the emitter "+k.Emit)
			return
		}
		emit(e)
	case k.HTML != nil:
		e.element(k.HTML)
	default:
		g.unsupported(id, n.Head+" has no HTML mapping")
	}
}

func emitHeading(e *emitCtx) {
	level := 1
	if v, ok := e.n.Prop("level"); ok {
		level = int(e.g.t.Node(v).Int)
	}
	e.element(&schema.HTMLSpec{Tag: fmt.Sprintf("h%d", level), Content: "text"})
}

// literal returns the value of a literal prop value node.
func (e *emitCtx) isLiteral(id ir.NodeID) bool {
	switch e.g.t.Node(id).Kind {
	case ir.Int, ir.Str, ir.Bool:
		return true
	}
	return false
}

// element emits an element described by an HTML spec: its classes,
// attributes, handlers, text content and UI children.
func (e *emitCtx) element(spec *schema.HTMLSpec) {
	g, n, k := e.g, e.n, e.k

	var atomics []string
	handlers := map[string]int{}
	for _, p := range n.Props {
		pd, ok := k.Prop(p.Key)
		if !ok {
			continue
		}
		if pd.Class != "" {
			if c := g.styleClass(pd, p.Value); c != "" {
				atomics = append(atomics, c)
			}
		}
		if _, isHandler := pd.Type.(schema.Handler); isHandler {
			event := strings.TrimPrefix(p.Key, "on-")
			handlers[event] = g.addHandler(g.stmt(p.Value))
			g.events[event] = true
		}
	}
	sort.Strings(atomics)
	classes := atomics
	if spec.Class != "" {
		classes = append([]string{spec.Class}, atomics...)
	}

	var b strings.Builder
	b.WriteString("<" + spec.Tag)
	for _, a := range spec.Attrs {
		fmt.Fprintf(&b, " %s=%q", a.Name, html.EscapeString(a.Value))
	}
	if len(classes) > 0 {
		fmt.Fprintf(&b, " class=%q", strings.Join(classes, " "))
	}
	fmt.Fprintf(&b, " data-k=%q", html.EscapeString(path.Of(g.t, e.id)))
	events := make([]string, 0, len(handlers))
	for ev := range handlers {
		events = append(events, ev)
	}
	sort.Strings(events)
	for _, ev := range events {
		fmt.Fprintf(&b, " data-h-%s=\"%d\"", ev, handlers[ev])
	}
	for _, name := range spec.BoolAttrs {
		v, ok := n.Prop(name)
		if !ok {
			continue
		}
		if vn := g.t.Node(v); e.isLiteral(v) {
			if vn.Bool {
				b.WriteString(" " + name)
			}
			continue
		}
		e.bindTo(name, v, func(node, expr string) string { return fmt.Sprintf("%s.%s = !!%s;", node, name, expr) })
	}
	b.WriteString(">")
	e.t.html.WriteString(b.String())

	if spec.Content != "" {
		if v, ok := n.Prop(spec.Content); ok {
			if vn := g.t.Node(v); vn.Kind == ir.Str {
				e.t.html.WriteString(html.EscapeString(vn.Text))
			} else {
				e.bindTo(spec.Content, v, func(node, expr string) string { return fmt.Sprintf("%s.textContent = %s;", node, expr) })
			}
		}
	}

	idx := 0
	for _, c := range n.Children {
		if cn := g.t.Node(c); cn.Kind == ir.List {
			g.ui(e.t, c, append(append([]int(nil), e.path...), idx))
			idx++
		}
	}
	e.t.html.WriteString("</" + spec.Tag + ">")
}

// bindTo emits a binding of a non-literal prop to this element: the code
// runs once at mount and again whenever one of the states or derived values
// the expression reads changes.
func (e *emitCtx) bindTo(what string, value ir.NodeID, assign func(node, expr string) string) {
	node := e.t.ref(e.path)
	stmt := assign(node, e.g.expr(value))
	deps := e.g.depSignals(value)
	if len(deps) == 0 {
		e.t.binds = append(e.t.binds, stmt)
		return
	}
	e.t.binds = append(e.t.binds, fmt.Sprintf("bind([%s], () => { %s });", strings.Join(deps, ", "), stmt))
}
