// Package check validates trees against the schema table. The structure
// pass checks conformance (heads, props, child slots, file shape); later
// passes add scopes, types and accessibility.
package check

import (
	"fmt"
	"sort"
	"strings"

	"github.com/npeters-dev/keel/internal/diag"
	"github.com/npeters-dev/keel/internal/ir"
	"github.com/npeters-dev/keel/internal/path"
	"github.com/npeters-dev/keel/internal/schema"
)

// Structure checks a whole file: its shape, every node against its kind,
// and duplicate :id values and declaration names. It does not resolve
// references or check types.
func Structure(t *ir.Tree) []diag.Diagnostic {
	ds, _, _ := structureTaint(t)
	return ds
}

// structureTaint is Structure that also returns the nodes it reported on
// (the type pass skips everything that contains one of them) and the nodes
// it rejected without looking inside (the type pass skips those, contents
// and all).
func structureTaint(t *ir.Tree) (ds []diag.Diagnostic, bad, opaque map[ir.NodeID]bool) {
	s := newStructure(t)
	s.children(0, schema.File(), t.Roots, true)
	s.duplicates()
	return s.sink.All(), s.bad, s.opaque
}

// StructureNode checks one node and its descendants against their kinds,
// without requiring that the node be allowed where it sits. It validates
// the examples in the schema table.
func StructureNode(t *ir.Tree, id ir.NodeID) []diag.Diagnostic {
	s := newStructure(t)
	s.descend(id)
	s.duplicates()
	return s.sink.All()
}

type structure struct {
	t       *ir.Tree
	src     *ir.Source
	sink    *diag.Sink
	actions map[string]bool    // names of declared actions, which may be called
	bad     map[ir.NodeID]bool // nodes a diagnostic was reported on
	opaque  map[ir.NodeID]bool // nodes rejected without descending into them
}

func newStructure(t *ir.Tree) *structure {
	s := &structure{t: t, src: t.Src, sink: diag.NewSink(), actions: map[string]bool{}, bad: map[ir.NodeID]bool{}, opaque: map[ir.NodeID]bool{}}
	t.WalkAll(func(n *ir.Node) {
		if n.Kind == ir.List && n.Head == "action" {
			if v, ok := n.Prop("name"); ok && t.Node(v).Kind == ir.Ident {
				s.actions[t.Node(v).Text] = true
			}
		}
	})
	return s
}

func (s *structure) report(id ir.NodeID, d diag.Diagnostic) {
	if id != 0 {
		d.Path = path.Of(s.t, id)
		s.bad[id] = true
	}
	s.sink.Add(d)
}

// reject marks a node whose contents the structure pass does not examine:
// it is not allowed where it sits, or its kind is unknown, or it has no head.
func (s *structure) reject(id ir.NodeID) {
	s.opaque[id] = true
	s.bad[id] = true
}

// headIdent is the span of the head identifier of a list node.
func (s *structure) headIdent(n *ir.Node) ir.Span { return headIdentSpan(s.src, n) }

// label is the span used to point at a node: "(Head" for lists, the whole
// atom otherwise.
func (s *structure) label(n *ir.Node) ir.Span { return labelSpan(s.src, n) }

func isSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\r' || c == '\n' }

func atomOf(n *ir.Node) (schema.Atom, bool) {
	switch n.Kind {
	case ir.Int:
		return schema.AtomInt, true
	case ir.Str:
		return schema.AtomStr, true
	case ir.Bool:
		return schema.AtomBool, true
	case ir.Ident:
		return schema.AtomIdent, true
	}
	return 0, false // keywords are never values
}

func describe(n *ir.Node) string {
	switch n.Kind {
	case ir.List:
		return n.Head
	case ir.Int:
		return fmt.Sprintf("integer %d", n.Int)
	case ir.Str:
		return fmt.Sprintf("string %q", n.Text)
	case ir.Bool:
		return fmt.Sprintf("boolean %t", n.Bool)
	case ir.Ident:
		return "identifier " + n.Text
	case ir.Keyword:
		return "keyword :" + n.Text
	}
	return "node"
}

func acceptsClass(a schema.Accept, c schema.Class) bool {
	for _, x := range a.Classes {
		if x == c {
			return true
		}
	}
	return false
}

func (s *structure) isAction(n *ir.Node) bool { return n.Kind == ir.List && s.actions[n.Head] }

func (s *structure) actionNames() []string {
	names := make([]string, 0, len(s.actions))
	for a := range s.actions {
		names = append(names, a)
	}
	sort.Strings(names)
	return names
}

// legalHeads lists the heads a position accepts, in table order, followed
// by the declared actions if the position takes expressions.
func (s *structure) legalHeads(a schema.Accept) []string {
	var out []string
	for _, k := range schema.All() {
		if a.AcceptsKind(k) {
			out = append(out, k.Head)
		}
	}
	if acceptsClass(a, schema.ClassExpr) {
		out = append(out, s.actionNames()...)
	}
	return out
}

// legalFor lists what a position accepts: atom kinds, then heads.
func (s *structure) legalFor(a schema.Accept) []string {
	var out []string
	for _, at := range a.Atoms {
		out = append(out, strings.ToLower(at.String()))
	}
	return append(out, s.legalHeads(a)...)
}

// position describes where a node sits: what it may be and how to name the
// place in messages.
type position struct {
	accept schema.Accept
	where  string
}

// node checks a node that sits in a prop value position.
func (s *structure) node(id ir.NodeID, pos position) {
	n := s.t.Node(id)
	if n.Kind != ir.List {
		if at, ok := atomOf(n); ok && pos.accept.AcceptsAtom(at) {
			return
		}
		s.reject(id)
		s.report(id, diag.E0104NotAllowed(s.src, n.Span, describe(n), pos.where, s.legalFor(pos.accept)))
		return
	}
	if n.Head == "" {
		s.reject(id)
		return // already reported by the parser (E0006)
	}
	k, ok := schema.Lookup(n.Head)
	switch {
	case ok && pos.accept.AcceptsKind(k):
		s.checkKind(id, k)
	case ok:
		s.reject(id)
		s.report(id, diag.E0104NotAllowed(s.src, s.label(n), n.Head, pos.where, s.legalHeads(pos.accept)))
	case s.isAction(n) && acceptsClass(pos.accept, schema.ClassExpr):
		s.actionCall(id)
	default:
		s.unknownKind(id, pos.where, s.legalHeads(pos.accept))
	}
}

func (s *structure) unknownKind(id ir.NodeID, where string, legal []string) {
	n := s.t.Node(id)
	s.reject(id)
	suggest := closest(n.Head, legal)
	s.report(id, diag.E0101UnknownKind(s.src, s.label(n), s.headIdent(n), n.Head, where, legal, suggest))
}

// descend checks a node that is already known to be allowed where it sits.
func (s *structure) descend(id ir.NodeID) {
	n := s.t.Node(id)
	if n.Kind != ir.List || n.Head == "" {
		if n.Kind == ir.List {
			s.reject(id)
		}
		return
	}
	if k, ok := schema.Lookup(n.Head); ok {
		s.checkKind(id, k)
		return
	}
	if s.isAction(n) {
		s.actionCall(id)
		return
	}
	s.unknownKind(id, "this position", nil)
}

// actionCall checks a call of a declared action: positional expression
// arguments only. The argument count and types are checked later.
func (s *structure) actionCall(id ir.NodeID) {
	n := s.t.Node(id)
	for _, p := range n.Props {
		s.report(id, diag.E0102UnknownProp(s.src, p.KeySpan, "call of action "+n.Head, p.Key, nil, ""))
	}
	arg := position{
		accept: schema.Accept{Classes: []schema.Class{schema.ClassExpr}, Atoms: []schema.Atom{schema.AtomInt, schema.AtomStr, schema.AtomBool, schema.AtomIdent}},
		where:  "an argument of " + n.Head,
	}
	for _, c := range n.Children {
		s.node(c, arg)
	}
}

// checkKind checks a list node against its kind: props, required props
// and child slots.
func (s *structure) checkKind(id ir.NodeID, k *schema.KindDef) {
	n := s.t.Node(id)

	// the props that an unknown prop was probably meant to be: a misspelled
	// required prop is one mistake, and the rename fix of E0102 covers it
	renamed := map[string]bool{}

	for _, p := range n.Props {
		pd, ok := k.Prop(p.Key)
		var pt schema.PropType
		switch {
		case ok:
			pt = pd.Type
		case k.OpenProps != nil:
			pt = k.OpenProps
		default:
			legal := make([]string, 0, 16)
			for _, key := range k.PropKeys() {
				legal = append(legal, ":"+key)
			}
			suggest := closest(":"+p.Key, legal)
			s.report(id, diag.E0102UnknownProp(s.src, p.KeySpan, k.Head, p.Key, legal, suggest))
			if suggest != "" {
				renamed[strings.TrimPrefix(suggest, ":")] = true
			}
			continue
		}
		s.node(p.Value, position{accept: pt.Shape(), where: fmt.Sprintf("prop :%s of %s", p.Key, k.Head)})
		if nm, isName := pt.(schema.Name); isName && len(nm.Values) > 0 {
			if v := s.t.Node(p.Value); v.Kind == ir.Ident && !contains(nm.Values, v.Text) {
				s.report(p.Value, diag.E0104NotAllowed(s.src, v.Span, describe(v), fmt.Sprintf("prop :%s of %s", p.Key, k.Head), nm.Values))
			}
		}
	}

	for _, pd := range k.AllProps() {
		if !pd.Required {
			continue
		}
		if _, present := n.Prop(pd.Key); present || renamed[pd.Key] {
			continue
		}
		if pd.A11y {
			s.report(id, diag.A0101MissingName(s.src, s.label(n), k.Head, pd.Key))
		} else {
			s.report(id, diag.E0103MissingProp(s.src, s.label(n), k.Head, pd.Key, pd.Type.String()))
		}
	}

	s.children(id, k, n.Children, false)
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// kidInfo classifies a child for slot matching.
type kidInfo struct {
	id   ir.NodeID
	skip bool // headless or unknown: reported, excluded from matching
}

// accepts reports whether slot accepts child id.
func (s *structure) accepts(a schema.Accept, id ir.NodeID) bool {
	n := s.t.Node(id)
	if n.Kind != ir.List {
		at, ok := atomOf(n)
		return ok && a.AcceptsAtom(at)
	}
	if k, ok := schema.Lookup(n.Head); ok {
		return a.AcceptsKind(k)
	}
	return s.isAction(n) && acceptsClass(a, schema.ClassExpr)
}

func slotFull(sl schema.Slot, count int) bool { return sl.Max >= 0 && count >= sl.Max }

// children matches kids to k's slots in order and reports unknown kinds,
// disallowed children, order and count problems. owner is 0 for the file.
func (s *structure) children(owner ir.NodeID, k *schema.KindDef, kids []ir.NodeID, file bool) {
	slots := k.Children
	counts := make([]int, len(slots))
	where := func(sl schema.Slot) string { return fmt.Sprintf("slot %q of %s", sl.Role, k.Head) }
	if file {
		where = func(sl schema.Slot) string { return "the top level of a file" }
	}

	// legal heads over all slots, for unknown kinds
	union := schema.Accept{}
	for _, sl := range slots {
		union.Classes = append(union.Classes, sl.Accept.Classes...)
		union.Heads = append(union.Heads, sl.Accept.Heads...)
		union.Atoms = append(union.Atoms, sl.Accept.Atoms...)
		union.Except = append(union.Except, sl.Accept.Except...)
	}
	if len(slots) == 1 {
		union = slots[0].Accept
	}

	si := 0
	skipped := 0 // unknown kinds: they may have been meant for a missing slot
	for _, id := range kids {
		n := s.t.Node(id)
		if n.Kind == ir.List && n.Head == "" {
			s.reject(id)
			skipped++
			continue
		}
		if n.Kind == ir.List {
			if _, known := schema.Lookup(n.Head); !known && !s.isAction(n) {
				w := fmt.Sprintf("%s, which takes no children", k.Head)
				if len(slots) > 0 {
					w = where(slots[0])
				}
				if file {
					w = "the top level of a file"
				}
				s.unknownKind(id, w, s.legalHeads(union))
				skipped++
				continue
			}
		}

		// first slot at or after si that accepts the child and has room
		found := -1
		for j := si; j < len(slots); j++ {
			if s.accepts(slots[j].Accept, id) && !slotFull(slots[j], counts[j]) {
				found = j
				break
			}
		}
		if found >= 0 {
			si = found
			counts[found]++
			s.descend(id)
			continue
		}

		// not placeable going forward: find out why
		first := -1
		for j := range slots {
			if s.accepts(slots[j].Accept, id) {
				first = j
				break
			}
		}
		switch {
		case first < 0:
			s.notAllowed(id, k, file, where, slots)
			skipped++ // it may have been meant for a slot that is still short
		case slotFull(slots[first], counts[first]):
			sl := slots[first]
			if file {
				s.report(id, diag.E0108FileStructure(s.src, s.label(n), fmt.Sprintf("a file may contain at most %d %s node", sl.Max, slotHeads(sl))))
			} else {
				s.report(id, diag.E0106TooMany(s.src, s.label(n), k.Head, sl.Role, sl.Max))
			}
			s.descend(id)
		default:
			sl := slots[first]
			order := make([]string, len(slots))
			for j, x := range slots {
				order[j] = x.Role
			}
			if file {
				s.report(id, diag.E0108FileStructure(s.src, s.label(n), fmt.Sprintf("%s must come before %s; the order is: %s", describe(n), slotHeads(slots[si]), strings.Join(slotOrder(slots), ", "))))
			} else {
				s.report(id, diag.E0107OutOfOrder(s.src, s.label(n), k.Head, describe(n), sl.Role, order))
			}
			counts[first]++ // misplaced, but present: do not also report it as missing
			s.descend(id)
		}
	}

	for j, sl := range slots {
		if counts[j] >= sl.Min {
			continue
		}
		if deficit := sl.Min - counts[j]; skipped >= deficit {
			skipped -= deficit // reported as an unknown kind already
			continue
		}
		var at ir.Span
		if owner != 0 {
			at = s.label(s.t.Node(owner))
		}
		legal := s.legalHeads(sl.Accept)
		if file {
			s.report(0, diag.E0108FileStructure(s.src, at, fmt.Sprintf("a file needs exactly %d %s node, found %d", sl.Min, slotHeads(sl), counts[j])))
			continue
		}
		s.report(owner, diag.E0105TooFew(s.src, at, k.Head, sl.Role, sl.Min, counts[j], legal))
	}
}

// notAllowed reports a child that no slot accepts.
func (s *structure) notAllowed(id ir.NodeID, k *schema.KindDef, file bool, where func(schema.Slot) string, slots []schema.Slot) {
	n := s.t.Node(id)
	s.reject(id)
	var legal []string
	for _, sl := range slots {
		legal = append(legal, s.legalFor(sl.Accept)...)
	}
	legal = dedupe(legal)
	if file {
		s.report(id, diag.E0108FileStructure(s.src, s.label(n), fmt.Sprintf("%s is not allowed at the top level of a file; expected %s", describe(n), strings.Join(legal, ", "))))
		return
	}
	w := "this position"
	if len(slots) == 1 {
		w = where(slots[0])
	} else if len(slots) > 1 {
		w = fmt.Sprintf("the children of %s", k.Head)
	}
	if len(slots) == 0 {
		w = fmt.Sprintf("%s, which takes no children", k.Head)
	}
	s.report(id, diag.E0104NotAllowed(s.src, s.label(n), describe(n), w, legal))
}

func slotHeads(sl schema.Slot) string {
	if len(sl.Accept.Heads) > 0 {
		return strings.Join(sl.Accept.Heads, "/")
	}
	return sl.Role
}

func slotOrder(slots []schema.Slot) []string {
	out := make([]string, len(slots))
	for i, sl := range slots {
		out[i] = slotHeads(sl)
	}
	return out
}

func dedupe(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, x := range in {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	return out
}

// duplicates reports repeated :id values and repeated declaration names.
func (s *structure) duplicates() {
	ids := map[string]ir.Span{}
	names := map[schema.Space]map[string]ir.Span{}
	where := func(sp ir.Span) string {
		l, c := s.src.Position(sp.Start)
		return fmt.Sprintf("%d:%d", l, c)
	}
	s.t.WalkAll(func(n *ir.Node) {
		if n.Kind != ir.List || n.Head == "" {
			return
		}
		if v, ok := n.Prop("id"); ok {
			if vn := s.t.Node(v); vn.Kind == ir.Str {
				if first, dup := ids[vn.Text]; dup {
					s.report(v, diag.E0109DuplicateID(s.src, vn.Span, vn.Text, where(first)))
				} else {
					ids[vn.Text] = vn.Span
				}
			}
		}
		k, ok := schema.Lookup(n.Head)
		if !ok {
			return
		}
		if d := k.Declares; d != nil {
			s.declared(names, n, d.NameProp, string(d.Space), schema.Space(d.Space), where)
		}
		if n.Head == "action" {
			params := map[string]ir.Span{}
			for _, c := range n.Children {
				if cn := s.t.Node(c); cn.Kind == ir.List && cn.Head == "param" {
					s.declaredIn(params, cn, "name", "parameter", where)
				}
			}
		}
		if n.Head == "Enum" {
			seen := map[string]ir.Span{}
			for _, c := range n.Children {
				if cn := s.t.Node(c); cn.Kind == ir.Ident {
					if first, dup := seen[cn.Text]; dup {
						s.report(c, diag.E0110DuplicateName(s.src, cn.Span, "variant", cn.Text, where(first)))
					} else {
						seen[cn.Text] = cn.Span
					}
				}
			}
		}
	})
}

func (s *structure) declared(all map[schema.Space]map[string]ir.Span, n *ir.Node, nameProp, label string, space schema.Space, where func(ir.Span) string) {
	if all[space] == nil {
		all[space] = map[string]ir.Span{}
	}
	s.declaredIn(all[space], n, nameProp, label, where)
}

func (s *structure) declaredIn(seen map[string]ir.Span, n *ir.Node, nameProp, label string, where func(ir.Span) string) {
	v, ok := n.Prop(nameProp)
	if !ok {
		return
	}
	vn := s.t.Node(v)
	if vn.Kind != ir.Ident {
		return
	}
	if first, dup := seen[vn.Text]; dup {
		s.report(v, diag.E0110DuplicateName(s.src, vn.Span, label, vn.Text, where(first)))
		return
	}
	seen[vn.Text] = vn.Span
}
