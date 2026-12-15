package check

import (
	"sort"

	"github.com/npeters-dev/keel/internal/diag"
	"github.com/npeters-dev/keel/internal/ir"
	"github.com/npeters-dev/keel/internal/path"
	"github.com/npeters-dev/keel/internal/schema"
)

type globalKind uint8

const (
	gState globalKind = iota + 1
	gDerived
	gAction
)

type paramInfo struct {
	name string
	typ  Type
	node ir.NodeID
}

// global is a declared state, derived value or action.
type global struct {
	kind globalKind
	name string
	node ir.NodeID // the declaration
	typ  Type      // state type; derived type once inferred
	// derived
	phase int // 0 new, 1 in progress, 2 done
	value ir.NodeID
	// action
	params []paramInfo
	body   ir.NodeID
	// opaque: the declaration has structure errors and was not checked; its
	// type is Invalid and a call is not checked against its parameters.
	opaque bool
}

type typeEntry struct {
	node ir.NodeID // the type declaration
	def  ir.NodeID // its type expression
	typ  Type
	busy bool
}

type checker struct {
	t    *ir.Tree
	src  *ir.Source
	sc   Scale
	sink *diag.Sink
	out  *Typed

	types     map[string]*typeEntry
	typeOrder []string

	globals map[string]*global
	order   []string // global names in declaration order

	// derived bookkeeping
	derivedStack []string
	derivedDeps  map[string]map[string]bool

	// action bookkeeping
	curAction string
	calls     map[string]map[string]ir.NodeID // caller -> callee -> call node

	// deps collects the states and derived values read by the expression
	// root currently being checked; nil when nothing is collected.
	deps map[string]bool

	forSources map[ir.NodeID]*forVar
	derivedSrc map[string]sourceResult

	// taint holds the nodes the structure pass reported on. A declaration,
	// expression or UI node that contains one is not checked (it is already
	// wrong); a declaration that is skipped still declares its name, with
	// the type Invalid, so that uses of it do not cascade.
	taint     map[ir.NodeID]bool
	taintMemo map[ir.NodeID]bool
	// opaque holds the nodes the structure pass rejected without looking
	// inside (an unknown kind, a node not allowed where it sits): nothing
	// below them was examined, so nothing below them is checked.
	opaque map[ir.NodeID]bool

	// noExpected is positive while checking an expression whose expected
	// type is Invalid: a literal that needs an expected type (E0208) stays
	// quiet, since the cause is already reported.
	noExpected int
}

// TypeCheck runs the type pass on a structurally valid tree (Structure
// reported no errors). Check runs both passes and also handles a tree with
// structure errors.
func TypeCheck(t *ir.Tree, sc Scale) (*Typed, []diag.Diagnostic) {
	return typeCheck(t, sc, nil, nil)
}

// typeCheck is TypeCheck that skips the nodes in taint and opaque (see
// checker.taint).
func typeCheck(t *ir.Tree, sc Scale, taint, opaque map[ir.NodeID]bool) (*Typed, []diag.Diagnostic) {
	c := &checker{
		taint: taint, opaque: opaque, taintMemo: map[ir.NodeID]bool{},
		t: t, src: t.Src, sc: sc, sink: diag.NewSink(),
		types:       map[string]*typeEntry{},
		globals:     map[string]*global{},
		derivedDeps: map[string]map[string]bool{},
		calls:       map[string]map[string]ir.NodeID{},
		forSources:  map[ir.NodeID]*forVar{},
		derivedSrc:  map[string]sourceResult{},
		out: &Typed{
			Tree:       t,
			Types:      make([]Type, len(t.Nodes)),
			Refs:       map[ir.NodeID]Ref{},
			Calls:      map[ir.NodeID]ir.NodeID{},
			Deps:       map[ir.NodeID][]string{},
			ForSources: map[ir.NodeID]ForSource{},
			Partial:    len(taint) > 0,
		},
	}
	c.run()
	return c.out, c.sink.All()
}

func (c *checker) report(id ir.NodeID, d diag.Diagnostic) {
	if id != 0 {
		d.Path = path.Of(c.t, id)
	}
	c.sink.Add(d)
}

func (c *checker) node(id ir.NodeID) *ir.Node { return c.t.Node(id) }

// reportNeedsExpected reports E0208 unless the missing expected type is
// itself the consequence of an earlier error.
func (c *checker) reportNeedsExpected(id ir.NodeID, d diag.Diagnostic) {
	if c.noExpected == 0 {
		c.report(id, d)
	}
}

// tainted reports whether id or anything below it was reported on by the
// structure pass.
func (c *checker) tainted(id ir.NodeID) bool {
	if len(c.taint) == 0 || id == 0 {
		return false
	}
	if v, ok := c.taintMemo[id]; ok {
		return v
	}
	n := c.node(id)
	bad := c.taint[id]
	for _, p := range n.Props {
		bad = bad || c.tainted(p.Value)
	}
	for _, ch := range n.Children {
		bad = bad || c.tainted(ch)
	}
	c.taintMemo[id] = bad
	return bad
}

// propTainted reports whether the value of any prop of n is tainted.
func (c *checker) propTainted(n *ir.Node) bool {
	for _, p := range n.Props {
		if c.tainted(p.Value) {
			return true
		}
	}
	return false
}

func (c *checker) label(id ir.NodeID) ir.Span { return labelSpan(c.src, c.node(id)) }

// propIdent returns the identifier text of a Name prop.
func (c *checker) propIdent(n *ir.Node, key string) (string, ir.NodeID, bool) {
	v, ok := n.Prop(key)
	if !ok {
		return "", 0, false
	}
	if vn := c.node(v); vn.Kind == ir.Ident {
		return vn.Text, v, true
	}
	return "", v, false
}

func (c *checker) appNode() (ir.NodeID, bool) {
	for _, r := range c.t.Roots {
		if n := c.node(r); n.Kind == ir.List && n.Head == "App" {
			return r, true
		}
	}
	return 0, false
}

func (c *checker) run() {
	c.declareTypes()
	app, ok := c.appNode()
	if !ok || c.opaque[app] {
		return
	}
	c.declareGlobals(app)
	c.checkStates()
	for _, name := range c.order {
		if g := c.globals[name]; g.kind == gDerived {
			c.forceDerived(g, 0)
		}
	}
	c.checkActions()
	c.checkUI(app)
	c.finish()
}

// finish computes whole-program results: action cycles, derived order and
// the exported For sources.
func (c *checker) finish() {
	c.reportActionCycles()
	c.computeDerivedOrder()
	for id, fv := range c.forSources {
		c.out.ForSources[id] = ForSource{State: fv.source, Key: fv.keyField, Reason: fv.reason}
	}
}

func (c *checker) computeDerivedOrder() {
	seen := map[string]bool{}
	var visit func(name string)
	visit = func(name string) {
		if seen[name] {
			return
		}
		seen[name] = true
		deps := make([]string, 0, len(c.derivedDeps[name]))
		for d := range c.derivedDeps[name] {
			deps = append(deps, d)
		}
		sort.Strings(deps)
		for _, d := range deps {
			if g := c.globals[d]; g != nil && g.kind == gDerived {
				visit(d)
			}
		}
		c.out.DerivedOrder = append(c.out.DerivedOrder, name)
	}
	for _, name := range c.order {
		if g := c.globals[name]; g.kind == gDerived {
			visit(name)
		}
	}
}

// reportActionCycles reports each cycle of action calls once.
func (c *checker) reportActionCycles() {
	state := map[string]int{} // 1 in progress, 2 done
	var stack []string
	reported := map[string]bool{}
	var visit func(name string)
	visit = func(name string) {
		state[name] = 1
		stack = append(stack, name)
		callees := make([]string, 0, len(c.calls[name]))
		for callee := range c.calls[name] {
			callees = append(callees, callee)
		}
		sort.Strings(callees)
		for _, callee := range callees {
			switch state[callee] {
			case 0:
				visit(callee)
			case 1:
				i := 0
				for stack[i] != callee {
					i++
				}
				chain := append(append([]string(nil), stack[i:]...), callee)
				members := append([]string(nil), stack[i:]...)
				sort.Strings(members)
				key := ""
				for _, m := range members {
					key += m + "\x00"
				}
				if !reported[key] {
					reported[key] = true
					call := c.calls[name][callee]
					c.report(call, diag.E0405CycleActions(c.src, c.label(call), chain))
				}
			}
		}
		stack = stack[:len(stack)-1]
		state[name] = 2
	}
	for _, name := range c.order {
		if g := c.globals[name]; g.kind == gAction && state[name] == 0 {
			visit(name)
		}
	}
}

func (c *checker) addDep(name string) {
	if c.deps != nil {
		c.deps[name] = true
	}
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// visibleNames lists the value names a reference could mean, for legal
// lists in diagnostics.
func (c *checker) visibleNames(sc *scope) []string {
	seen := map[string]bool{}
	var out []string
	for _, n := range sc.names() {
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	var globals []string
	for _, name := range c.order {
		if g := c.globals[name]; g.kind != gAction && !seen[name] {
			globals = append(globals, name)
		}
	}
	sort.Strings(globals)
	return append(out, globals...)
}

var _ = schema.LanguageVersion
