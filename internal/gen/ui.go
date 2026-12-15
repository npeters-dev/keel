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

// tmpl is one HTML template and the code that wires its nodes. Every If
// branch and every For row has its own template.
type tmpl struct {
	id    int
	html  strings.Builder
	decls []string          // const nT_N = rT.childNodes[..]...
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
	v := fmt.Sprintf("n%d_%d", t.id, len(t.nodes))
	t.nodes[key] = v
	t.decls = append(t.decls, fmt.Sprintf("const %s = %s;", v, key))
	return v
}

// mount is the code that clones the template, finds its nodes and runs its
// bindings. The clone is left in the template's root variable.
func (t *tmpl) mount() string {
	var b strings.Builder
	fmt.Fprintf(&b, "const %s = tpl(%s);\n", t.root(), jsString(t.name()))
	for _, d := range t.decls {
		b.WriteString(d + "\n")
	}
	for _, bd := range t.binds {
		b.WriteString(bd + "\n")
	}
	return b.String()
}

// emitCtx is the context of one UI node being emitted.
type emitCtx struct {
	g    *generator
	t    *tmpl
	id   ir.NodeID
	n    *ir.Node
	k    *schema.KindDef
	path []int // child-index path of this node's first DOM node in the template
}

type emitFunc func(e *emitCtx)

// emitters are the hooks named by KindDef.Emit.
var emitters map[string]emitFunc

func init() {
	emitters = map[string]emitFunc{
		"heading":     emitHeading,
		"icon-button": emitIconButton,
		"input":       emitInput,
		"checkbox":    emitCheckbox,
		"if":          emitIf,
		"for":         emitFor,
		"app":         notNested,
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

// ---- shared pieces ------------------------------------------------------

func (e *emitCtx) isLiteral(id ir.NodeID) bool {
	switch e.g.t.Node(id).Kind {
	case ir.Int, ir.Str, ir.Bool:
		return true
	}
	return false
}

// child returns the path of the i-th DOM child of this node's element.
func (e *emitCtx) child(i int) []int { return append(append([]int(nil), e.path...), i) }

// classAttr is the ` class="..."` attribute: the base class, then the
// sorted atomic classes of the node's style props.
func (e *emitCtx) classAttr(base string) string {
	var atomics []string
	for _, p := range e.n.Props {
		if pd, ok := e.k.Prop(p.Key); ok && pd.Class != "" {
			if c := e.g.styleClass(pd, p.Value); c != "" {
				atomics = append(atomics, c)
			}
		}
	}
	sort.Strings(atomics)
	classes := atomics
	if base != "" {
		classes = append([]string{base}, atomics...)
	}
	if len(classes) == 0 {
		return ""
	}
	return fmt.Sprintf(" class=%q", strings.Join(classes, " "))
}

// dataK is the tooling attribute that addresses the node.
func (e *emitCtx) dataK() string {
	return fmt.Sprintf(" data-k=%q", html.EscapeString(path.Of(e.g.t, e.id)))
}

// handlerAttrs registers the node's handler props and the extra handlers
// the kind adds (event name -> body), and returns their attributes in event
// order.
func (e *emitCtx) handlerAttrs(extra map[string]func() string) string {
	g := e.g
	ids := map[string]int{}
	for _, p := range e.n.Props {
		if pd, ok := e.k.Prop(p.Key); ok {
			if _, isHandler := pd.Type.(schema.Handler); isHandler {
				event := strings.TrimPrefix(p.Key, "on-")
				value := p.Value
				ids[event] = g.handler(func() string { return g.stmt(value) })
				g.events[event] = true
			}
		}
	}
	for event, body := range extra {
		ids[event] = g.handler(body)
		g.events[event] = true
	}
	events := make([]string, 0, len(ids))
	for ev := range ids {
		events = append(events, ev)
	}
	sort.Strings(events)
	var b strings.Builder
	for _, ev := range events {
		fmt.Fprintf(&b, " data-h-%s=\"%d\"", ev, ids[ev])
	}
	return b.String()
}

// boolAttrs writes literal boolean attributes and binds dynamic ones.
func (e *emitCtx) boolAttrs(names []string) string {
	var b strings.Builder
	for _, name := range names {
		v, ok := e.n.Prop(name)
		if !ok {
			continue
		}
		if e.isLiteral(v) {
			if e.g.t.Node(v).Bool {
				b.WriteString(" " + name)
			}
			continue
		}
		name := name
		e.bindAt(e.path, v, func(node, expr string) string { return fmt.Sprintf("%s.%s = !!%s;", node, name, expr) })
	}
	return b.String()
}

// attrOrBind writes a Str prop as an attribute: baked when literal, bound
// to the element at p when not.
func (e *emitCtx) attrOrBind(attr, prop string, p []int) string {
	v, ok := e.n.Prop(prop)
	if !ok {
		return ""
	}
	if vn := e.g.t.Node(v); vn.Kind == ir.Str {
		return fmt.Sprintf(" %s=%q", attr, html.EscapeString(vn.Text))
	}
	e.bindAt(p, v, func(node, expr string) string {
		return fmt.Sprintf("%s.setAttribute(%s, %s);", node, jsString(attr), expr)
	})
	return ""
}

// textOrBind writes a Str prop as the text of the element at p: baked when
// literal, bound when not.
func (e *emitCtx) textOrBind(prop string, p []int) {
	v, ok := e.n.Prop(prop)
	if !ok {
		return
	}
	if vn := e.g.t.Node(v); vn.Kind == ir.Str {
		e.t.html.WriteString(html.EscapeString(vn.Text))
		return
	}
	e.bindAt(p, v, func(node, expr string) string { return fmt.Sprintf("%s.textContent = %s;", node, expr) })
}

// bindAt emits a binding of a non-literal value to the node at path p: the
// code runs once at mount and again whenever a state, derived value or row
// the expression reads changes.
func (e *emitCtx) bindAt(p []int, value ir.NodeID, assign func(node, expr string) string) {
	node := e.t.ref(p)
	stmt := assign(node, e.g.expr(value))
	deps := append(e.g.depSignals(value), e.g.rowDeps(value)...)
	if len(deps) == 0 {
		e.t.binds = append(e.t.binds, stmt)
		return
	}
	e.t.binds = append(e.t.binds, fmt.Sprintf("bind([%s], () => { %s });", strings.Join(deps, ", "), stmt))
}

// children emits the UI children of this node's element.
func (e *emitCtx) children() {
	idx := 0
	for _, c := range e.n.Children {
		if cn := e.g.t.Node(c); cn.Kind == ir.List {
			e.g.ui(e.t, c, e.child(idx))
			idx++
		}
	}
}

// ---- elements described by an HTML spec ------------------------------------

// element emits an element described by an HTML spec: its classes,
// attributes, handlers, text content and UI children.
func (e *emitCtx) element(spec *schema.HTMLSpec) {
	var b strings.Builder
	b.WriteString("<" + spec.Tag)
	for _, a := range spec.Attrs {
		fmt.Fprintf(&b, " %s=%q", a.Name, html.EscapeString(a.Value))
	}
	b.WriteString(e.classAttr(spec.Class))
	b.WriteString(e.dataK())
	b.WriteString(e.handlerAttrs(nil))
	b.WriteString(e.boolAttrs(spec.BoolAttrs))
	b.WriteString(">")
	e.t.html.WriteString(b.String())
	if spec.Content != "" {
		e.textOrBind(spec.Content, e.path)
	}
	e.children()
	e.t.html.WriteString("</" + spec.Tag + ">")
}

func emitHeading(e *emitCtx) {
	level := 1
	if v, ok := e.n.Prop("level"); ok {
		level = int(e.g.t.Node(v).Int)
	}
	e.element(&schema.HTMLSpec{Tag: fmt.Sprintf("h%d", level), Content: "text"})
}

// ---- controls ---------------------------------------------------------------

// icons are the paths of the icon set, drawn on a 24 by 24 grid and styled
// by the base stylesheet.
var icons = map[string]string{
	"trash": "M3 6h18M8 6V4h8v2M6 6l1 14h10l1-14M10 10v6M14 10v6",
	"plus":  "M12 5v14M5 12h14",
	"check": "M5 12l5 5L20 7",
	"close": "M6 6l12 12M18 6L6 18",
}

func emitIconButton(e *emitCtx) {
	var b strings.Builder
	b.WriteString(`<button type="button"`)
	b.WriteString(e.attrOrBind("aria-label", "label", e.path))
	b.WriteString(e.classAttr(""))
	b.WriteString(e.dataK())
	b.WriteString(e.handlerAttrs(nil))
	b.WriteString(e.boolAttrs([]string{"disabled"}))
	b.WriteString(">")
	name := "close"
	if v, ok := e.n.Prop("icon"); ok {
		name = e.g.variant(v)
	}
	fmt.Fprintf(&b, `<svg viewBox="0 0 24 24" aria-hidden="true"><path d=%q/></svg></button>`, icons[name])
	e.t.html.WriteString(b.String())
}

func emitInput(e *emitCtx) {
	g := e.g
	bindID, _ := e.n.Prop("bind")
	var b strings.Builder
	b.WriteString(`<input type="text"`)
	b.WriteString(e.attrOrBind("aria-label", "label", e.path))
	b.WriteString(e.classAttr(""))
	b.WriteString(e.dataK())
	b.WriteString(e.handlerAttrs(map[string]func() string{
		"input": func() string { return g.writePath(bindID, "el.value") },
	}))
	b.WriteString(">")
	e.t.html.WriteString(b.String())
	// the value follows the state; writing only when it differs keeps the
	// cursor where the user left it
	e.bindAt(e.path, bindID, func(node, expr string) string {
		return fmt.Sprintf("{ const v = %s; if (%s.value !== v) %s.value = v; }", expr, node, node)
	})
}

func emitCheckbox(e *emitCtx) {
	g := e.g
	bindID, _ := e.n.Prop("bind")
	var b strings.Builder
	b.WriteString("<label")
	b.WriteString(e.classAttr(""))
	b.WriteString(e.dataK())
	b.WriteString(">")
	b.WriteString(`<input type="checkbox"`)
	b.WriteString(e.handlerAttrs(map[string]func() string{
		"change": func() string { return g.writePath(bindID, "el.checked") },
	}))
	b.WriteString("><span>")
	e.t.html.WriteString(b.String())
	e.textOrBind("label", e.child(1))
	e.t.html.WriteString("</span></label>")
	e.bindAt(e.child(0), bindID, func(node, expr string) string { return fmt.Sprintf("%s.checked = !!%s;", node, expr) })
}

// ---- dynamic regions ---------------------------------------------------------

// branch compiles the first UI child of node into its own template and
// returns the JavaScript function that mounts it.
func (e *emitCtx) branch(of ir.NodeID) string {
	g := e.g
	var body ir.NodeID
	for _, c := range g.t.Node(of).Children {
		if cn := g.t.Node(c); cn.Kind == ir.List {
			body = c
			break
		}
	}
	t := g.newTemplate()
	g.ui(t, body, []int{0})
	return fmt.Sprintf("() => {\n%sreturn %s;\n}", t.mount(), t.root())
}

func emitIf(e *emitCtx) {
	g := e.g
	e.t.html.WriteString("<!--if-->")
	anchor := e.t.ref(e.path)

	var branches []string
	hasElse := false
	for _, c := range e.n.Children {
		cn := g.t.Node(c)
		switch cn.Head {
		case "then":
			branches = append([]string{e.branch(c)}, branches...)
		case "else":
			hasElse = true
			branches = append(branches, e.branch(c))
		}
	}
	test, _ := e.n.Prop("test")
	otherwise := "-1"
	if hasElse {
		otherwise = "1"
	}
	deps := append(g.depSignals(test), g.rowDeps(test)...)
	e.t.binds = append(e.t.binds, fmt.Sprintf("cond(%s, [%s], () => (%s ? 0 : %s), [\n%s\n]);",
		anchor, strings.Join(deps, ", "), g.expr(test), otherwise, strings.Join(branches, ",\n")))
}

func emitFor(e *emitCtx) {
	g := e.g
	e.t.html.WriteString("<!--for-->")
	anchor := e.t.ref(e.path)

	each, _ := e.n.Prop("each")
	keyID, _ := e.n.Prop("key")
	keyNode := g.t.Node(keyID)
	key := "undefined"
	if keyNode.Kind == ir.List && len(keyNode.Children) == 2 {
		key = jsMember("it", g.t.Node(keyNode.Children[1]).Text)
	}

	var body ir.NodeID
	for _, c := range e.n.Children {
		if cn := g.t.Node(c); cn.Kind == ir.List {
			body = c
		}
	}
	rt := g.newTemplate()
	g.ui(rt, body, []int{0})
	row := fmt.Sprintf("row%d", e.id)
	mk := fmt.Sprintf("(item) => {\nconst %[1]s = { item: sig(item) };\n%[1]s.dispose = scope(() => {\n%[2]s%[1]s.el = %[3]s.childNodes[0];\n});\nreturn reg(%[1]s, %[4]d);\n}",
		row, rt.mount(), rt.root(), e.id)

	deps := append(g.depSignals(each), g.rowDeps(each)...)
	e.t.binds = append(e.t.binds, fmt.Sprintf("each(%s, [%s], () => %s, it => %s, %s);",
		anchor, strings.Join(deps, ", "), g.expr(each), key, mk))
}
