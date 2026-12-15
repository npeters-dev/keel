package check

import (
	"sort"

	"github.com/npeters-dev/keel/internal/ir"
	"github.com/npeters-dev/keel/internal/schema"
)

// local is a name bound in a scope: an action parameter or a name
// introduced by :as.
type local struct {
	kind RefKind
	typ  Type
	decl ir.NodeID
	fv   *forVar // set for the row variable of a For
}

// forVar carries what write-back needs to know about a For row variable.
type forVar struct {
	node     ir.NodeID
	binder   string
	keyField string // the field named by :key; "" if the key is invalid
	source   string // the state list the rows come from; "" if none
	reason   string // why there is no source
}

// scope is a chain of local names.
type scope struct {
	parent *scope
	vars   map[string]*local
}

func (s *scope) child() *scope { return &scope{parent: s, vars: map[string]*local{}} }

func (s *scope) lookup(name string) *local {
	for cur := s; cur != nil; cur = cur.parent {
		if l, ok := cur.vars[name]; ok {
			return l
		}
	}
	return nil
}

func (s *scope) bind(name string, l *local) {
	if s.vars == nil {
		s.vars = map[string]*local{}
	}
	s.vars[name] = l
}

// names lists the local names visible from s, sorted.
func (s *scope) names() []string {
	seen := map[string]bool{}
	for cur := s; cur != nil; cur = cur.parent {
		for n := range cur.vars {
			seen[n] = true
		}
	}
	out := make([]string, 0, len(seen))
	for n := range seen {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// tenv holds the type variables and the types of already-checked props of
// one node while its slots and props are matched against the table.
type tenv struct {
	vars     map[string]Type // type variables such as T
	props    map[string]Type // the type of each checked prop, by key
	children map[string]Type // the type of the expression in each slot, by role
}

func newTenv() *tenv {
	return &tenv{vars: map[string]Type{}, props: map[string]Type{}, children: map[string]Type{}}
}

// resolve turns a spec into a concrete type, or nil if it is open (Any,
// an unbound variable, or anything that depends on one).
func (e *tenv) resolve(spec schema.TypeSpec) Type {
	if spec == nil {
		return nil
	}
	if name, ok := schema.BasicName(spec); ok {
		switch name {
		case "Int":
			return Int
		case "Str":
			return Str
		case "Bool":
			return Bool
		case "Action":
			return Action
		}
		return nil // Any, Displayable
	}
	if elem, ok := schema.ListElem(spec); ok {
		if inner := e.resolve(elem); inner != nil {
			return &ListType{Elem: inner}
		}
		return nil
	}
	if v, ok := schema.VarName(spec); ok {
		return e.vars[v]
	}
	if p, ok := schema.OfPropName(spec); ok {
		return e.props[p]
	}
	if p, ok := schema.ElemOfProp(spec); ok {
		if l, ok := e.props[p].(*ListType); ok {
			return l.Elem
		}
		return nil
	}
	if r, ok := schema.OfChildRole(spec); ok {
		return e.children[r]
	}
	return nil
}

// seed unifies a result spec with an expected type, so that, for example,
// (list) checked against (List Todo) knows its element type.
func (e *tenv) seed(spec schema.TypeSpec, expected Type) {
	if spec == nil || IsInvalid(expected) {
		return
	}
	if v, ok := schema.VarName(spec); ok {
		if e.vars[v] == nil {
			e.vars[v] = expected
		}
		return
	}
	if elem, ok := schema.ListElem(spec); ok {
		if l, ok := expected.(*ListType); ok {
			e.seed(elem, l.Elem)
		}
	}
}

// expandSlots assigns n children of a structurally valid node to slot
// indexes: each slot first takes its minimum, and the remaining children go
// to the first slot with room, in order.
func expandSlots(slots []schema.Slot, n int) []int {
	taken := make([]int, len(slots))
	minTotal := 0
	for i, s := range slots {
		taken[i] = s.Min
		minTotal += s.Min
	}
	extra := n - minTotal
	for i, s := range slots {
		if extra <= 0 {
			break
		}
		room := extra
		if s.Max >= 0 {
			room = min(extra, s.Max-s.Min)
		}
		taken[i] += room
		extra -= room
	}
	out := make([]int, 0, n)
	for i, c := range taken {
		for j := 0; j < c && len(out) < n; j++ {
			out = append(out, i)
		}
	}
	for len(out) < n { // only for a malformed node; keeps indexing safe
		out = append(out, len(slots)-1)
	}
	return out
}
