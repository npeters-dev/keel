package gen

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/npeters-dev/keel/internal/check"
	"github.com/npeters-dev/keel/internal/ir"
)

// exprEmit compiles one expression kind to a JavaScript expression.
type exprEmit func(g *generator, id ir.NodeID, n *ir.Node) string

// stmtEmit compiles one Action kind to JavaScript statements.
type stmtEmit func(g *generator, id ir.NodeID, n *ir.Node) string

// The registries are keyed by head. Adding a form means adding an entry.
var (
	exprEmitters map[string]exprEmit
	stmtEmitters map[string]stmtEmit
)

func init() {
	exprEmitters = map[string]exprEmit{
		"+": binop("+"), "-": binop("-"), "*": binop("*"),
		"div": call("div"), "mod": call("mod"),
		"<": binop("<"), "<=": binop("<="), ">": binop(">"), ">=": binop(">="),
		"and": binop("&&"), "or": binop("||"),
		"not":     emitNot,
		"=":       equality(false),
		"!=":      equality(true),
		"fmt":     emitFmt,
		"trim":    emitTrim,
		"count":   emitCount,
		"next-id": call("nextId"),
		"where":   emitWhere,
		"if":      emitIfExpr,
		"match":   emitMatchExpr,
		"list":    emitList,
		"record":  emitRecord,
		"sym":     emitSym,
		"field":   emitField,
	}
	stmtEmitters = map[string]stmtEmit{
		"set":    emitSet,
		"push":   emitPush,
		"remove": emitRemove,
		"toggle": emitToggle,
		"do":     emitDo,
		"when":   emitWhen,
		"if":     emitIfStmt,
		"match":  emitMatchStmt,
	}
}

// expr compiles a value expression.
func (g *generator) expr(id ir.NodeID) string {
	n := g.t.Node(id)
	switch n.Kind {
	case ir.Int:
		return strconv.FormatInt(n.Int, 10)
	case ir.Str:
		return jsString(n.Text)
	case ir.Bool:
		return strconv.FormatBool(n.Bool)
	case ir.Ident:
		return g.ref(id)
	case ir.List:
		if emit, ok := exprEmitters[n.Head]; ok {
			return emit(g, id, n)
		}
	}
	g.unsupported(id, "expression "+n.Head)
	return "undefined"
}

// ref compiles a reference to a state, derived value, parameter or local.
func (g *generator) ref(id ir.NodeID) string {
	r, ok := g.typed.Refs[id]
	if !ok {
		g.unsupported(id, "an unresolved reference")
		return "undefined"
	}
	switch r.Kind {
	case check.RefState:
		return mangle("s_", r.Name) + ".v"
	case check.RefDerived:
		return "get(" + mangle("d_", r.Name) + ")"
	case check.RefParam:
		return mangle("p_", r.Name)
	case check.RefLocal:
		switch g.t.Node(r.Decl).Head {
		case "where":
			return mangle("l_", r.Name)
		case "For":
			return g.rowValue(r.Decl)
		}
	}
	g.unsupported(id, "a reference to "+r.Name)
	return "undefined"
}

// rowValue is the current value of the row variable of a For. In a binding
// it is the row's item. In a handler it is read from the source list by
// key when the rows can be written back, so reads see earlier writes of
// the same handler.
func (g *generator) rowValue(forID ir.NodeID) string {
	row := fmt.Sprintf("row%d", forID)
	if g.hctx == nil {
		return row + ".item.v"
	}
	g.hctx.rows[forID] = true
	if src := g.typed.ForSources[forID]; src.State != "" {
		return fmt.Sprintf("rowNow(%s, %s, %s)", row, mangle("s_", src.State), jsString(src.Key))
	}
	return row + ".item.v"
}

func (g *generator) args(n *ir.Node) []string {
	out := make([]string, len(n.Children))
	for i, c := range n.Children {
		out[i] = g.expr(c)
	}
	return out
}

func binop(op string) exprEmit {
	return func(g *generator, id ir.NodeID, n *ir.Node) string {
		a := g.args(n)
		return "(" + a[0] + " " + op + " " + a[1] + ")"
	}
}

func call(fn string) exprEmit {
	return func(g *generator, id ir.NodeID, n *ir.Node) string {
		return fn + "(" + strings.Join(g.args(n), ", ") + ")"
	}
}

func emitNot(g *generator, id ir.NodeID, n *ir.Node) string {
	return "(!" + g.expr(n.Children[0]) + ")"
}

func emitTrim(g *generator, id ir.NodeID, n *ir.Node) string {
	return g.expr(n.Children[0]) + ".trim()"
}

func emitCount(g *generator, id ir.NodeID, n *ir.Node) string {
	return g.expr(n.Children[0]) + ".length"
}

// isScalar reports whether values of the type compare with ===.
func (g *generator) isScalar(id ir.NodeID) bool {
	switch t := g.typed.Types[id].(type) {
	case *check.EnumType:
		return true
	default:
		return t == check.Int || t == check.Str || t == check.Bool
	}
}

func equality(negate bool) exprEmit {
	return func(g *generator, id ir.NodeID, n *ir.Node) string {
		a := g.args(n)
		if g.isScalar(n.Children[0]) {
			op := "==="
			if negate {
				op = "!=="
			}
			return "(" + a[0] + " " + op + " " + a[1] + ")"
		}
		s := "eq(" + a[0] + ", " + a[1] + ")"
		if negate {
			return "(!" + s + ")"
		}
		return s
	}
}

// emitFmt turns (fmt "a {} b" x) into "a " + x + " b". The result always
// starts with a string literal so that numbers concatenate as text.
func emitFmt(g *generator, id ir.NodeID, n *ir.Node) string {
	parts := strings.Split(g.t.Node(n.Children[0]).Text, "{}")
	out := jsString(parts[0])
	for i, p := range parts[1:] {
		out += " + (" + g.expr(n.Children[1+i]) + ")"
		if p != "" {
			out += " + " + jsString(p)
		}
	}
	return "(" + out + ")"
}

func emitWhere(g *generator, id ir.NodeID, n *ir.Node) string {
	in, _ := n.Prop("in")
	as, _ := n.Prop("as")
	binder := mangle("l_", g.t.Node(as).Text)
	return g.expr(in) + ".filter(" + binder + " => " + g.expr(n.Children[0]) + ")"
}

func emitIfExpr(g *generator, id ir.NodeID, n *ir.Node) string {
	a := g.args(n)
	return "(" + a[0] + " ? " + a[1] + " : " + a[2] + ")"
}

// variant reads the name of a (sym name) pattern.
func (g *generator) variant(id ir.NodeID) string {
	n := g.t.Node(id)
	if n.Kind == ir.List && len(n.Children) == 1 {
		return g.t.Node(n.Children[0]).Text
	}
	return ""
}

// emitMatchExpr compiles a match over an enum (a string) to a chain of
// conditionals; the last case needs no test because the match is
// exhaustive.
func emitMatchExpr(g *generator, id ir.NodeID, n *ir.Node) string {
	cases := n.Children[1:]
	var chain strings.Builder
	for i, cs := range cases {
		cn := g.t.Node(cs)
		value := g.expr(cn.Children[1])
		if i == len(cases)-1 {
			chain.WriteString(value)
			break
		}
		chain.WriteString("m === " + jsString(g.variant(cn.Children[0])) + " ? " + value + " : ")
	}
	return "((m) => " + chain.String() + ")(" + g.expr(n.Children[0]) + ")"
}

func emitList(g *generator, id ir.NodeID, n *ir.Node) string {
	return "[" + strings.Join(g.args(n), ", ") + "]"
}

func emitRecord(g *generator, id ir.NodeID, n *ir.Node) string {
	fields := make([]string, len(n.Props))
	for i, p := range n.Props {
		fields[i] = jsKey(p.Key) + ": " + g.expr(p.Value)
	}
	return "{" + strings.Join(fields, ", ") + "}"
}

func emitSym(g *generator, id ir.NodeID, n *ir.Node) string {
	return jsString(g.variant(id))
}

func emitField(g *generator, id ir.NodeID, n *ir.Node) string {
	return jsMember(g.expr(n.Children[0]), g.t.Node(n.Children[1]).Text)
}

// ---- statements -------------------------------------------------------

// stmt compiles an Action expression to JavaScript statements.
func (g *generator) stmt(id ir.NodeID) string {
	n := g.t.Node(id)
	if n.Kind != ir.List {
		g.unsupported(id, "an action that is not a form")
		return ""
	}
	if emit, ok := stmtEmitters[n.Head]; ok {
		return emit(g, id, n)
	}
	if decl, ok := g.typed.Calls[id]; ok {
		_ = decl
		return mangle("a_", n.Head) + "(" + strings.Join(g.args(n), ", ") + ");"
	}
	g.unsupported(id, "action "+n.Head)
	return ""
}

// pathParts splits a path into its root reference node and field names.
func (g *generator) pathParts(id ir.NodeID) (ir.NodeID, []string) {
	n := g.t.Node(id)
	if n.Kind == ir.List && n.Head == "field" && len(n.Children) == 2 {
		root, fields := g.pathParts(n.Children[0])
		return root, append(fields, g.t.Node(n.Children[1]).Text)
	}
	return id, nil
}

// writePath compiles a write of the JavaScript value to a path. A path
// rooted at a state replaces that state (by an immutable update when it
// goes through fields); a path rooted at a For row is written back to the
// list the rows come from, replacing the row with the same key.
func (g *generator) writePath(pathID ir.NodeID, value string) string {
	rootID, fields := g.pathParts(pathID)
	r, ok := g.typed.Refs[rootID]
	if ok && r.Kind == check.RefLocal && g.t.Node(r.Decl).Head == "For" {
		return g.writeRow(pathID, r.Decl, fields, value)
	}
	if !ok || r.Kind != check.RefState {
		g.unsupported(pathID, "a write to this path")
		return ""
	}
	s := mangle("s_", r.Name)
	if len(fields) == 0 {
		return "put(" + s + ", " + value + ");"
	}
	keys := make([]string, len(fields))
	for i, f := range fields {
		keys[i] = jsString(f)
	}
	return "put(" + s + ", setIn(" + s + ".v, [" + strings.Join(keys, ", ") + "], " + value + "));"
}

// writeRow writes a field of a For row back to its source list.
func (g *generator) writeRow(at, forID ir.NodeID, fields []string, value string) string {
	src := g.typed.ForSources[forID]
	if g.hctx == nil || src.State == "" || len(fields) == 0 {
		g.unsupported(at, "a write to a For row here")
		return ""
	}
	g.hctx.rows[forID] = true
	keys := make([]string, len(fields))
	for i, f := range fields {
		keys[i] = jsString(f)
	}
	s := mangle("s_", src.State)
	same := jsMember("r", src.Key) + " === " + jsMember(fmt.Sprintf("row%d.item.v", forID), src.Key)
	return fmt.Sprintf("put(%s, %s.v.map(r => %s ? setIn(r, [%s], %s) : r));", s, s, same, strings.Join(keys, ", "), value)
}

func emitSet(g *generator, id ir.NodeID, n *ir.Node) string {
	return g.writePath(n.Children[0], g.expr(n.Children[1]))
}

func emitToggle(g *generator, id ir.NodeID, n *ir.Node) string {
	return g.writePath(n.Children[0], "!"+g.expr(n.Children[0]))
}

func emitPush(g *generator, id ir.NodeID, n *ir.Node) string {
	return g.writePath(n.Children[0], "[..."+g.expr(n.Children[0])+", "+g.expr(n.Children[1])+"]")
}

// emitRemove removes the items whose key field equals the given item's.
func emitRemove(g *generator, id ir.NodeID, n *ir.Node) string {
	key := "id"
	if by, ok := n.Prop("by"); ok {
		key = g.t.Node(by).Text
	}
	filter := g.expr(n.Children[0]) + ".filter(x => " + jsMember("x", key) + " !== " + jsMember("it", key) + ")"
	return "{ const it = " + g.expr(n.Children[1]) + "; " + g.writePath(n.Children[0], filter) + " }"
}

func emitDo(g *generator, id ir.NodeID, n *ir.Node) string {
	parts := make([]string, len(n.Children))
	for i, c := range n.Children {
		parts[i] = g.stmt(c)
	}
	return strings.Join(parts, "\n")
}

func emitWhen(g *generator, id ir.NodeID, n *ir.Node) string {
	return "if (" + g.expr(n.Children[0]) + ") {\n" + g.stmt(n.Children[1]) + "\n}"
}

func emitIfStmt(g *generator, id ir.NodeID, n *ir.Node) string {
	return "if (" + g.expr(n.Children[0]) + ") {\n" + g.stmt(n.Children[1]) + "\n} else {\n" + g.stmt(n.Children[2]) + "\n}"
}

func emitMatchStmt(g *generator, id ir.NodeID, n *ir.Node) string {
	var b strings.Builder
	b.WriteString("switch (" + g.expr(n.Children[0]) + ") {\n")
	for _, cs := range n.Children[1:] {
		cn := g.t.Node(cs)
		b.WriteString("case " + jsString(g.variant(cn.Children[0])) + ": {\n" + g.stmt(cn.Children[1]) + "\nbreak;\n}\n")
	}
	b.WriteString("}")
	return b.String()
}

var _ = fmt.Sprintf
