package check

import (
	"github.com/npeters-dev/keel/internal/diag"
	"github.com/npeters-dev/keel/internal/ir"
)

// RefKind says what an identifier refers to.
type RefKind uint8

const (
	RefState   RefKind = iota + 1 // a declared state
	RefDerived                    // a declared derived value
	RefParam                      // an action parameter
	RefLocal                      // a name introduced by :as (For, where)
)

// Ref is the resolution of an identifier node.
type Ref struct {
	Kind RefKind
	Name string
	Decl ir.NodeID // the declaration or the node that introduced the name
}

// ForSource describes where the rows of a For come from, which decides
// whether bindings inside it can write back. State is empty when rows
// cannot be written back.
type ForSource struct {
	State  string // the state list the rows come from
	Key    string // the For :key field, by which rows are matched on write-back
	Reason string // why there is no State
}

// Typed is the checked tree: the original tree plus side tables indexed by
// node. The checker never changes the tree.
type Typed struct {
	Tree  *ir.Tree
	Types []Type                  // type of every expression node, by NodeID (nil for other nodes)
	Refs  map[ir.NodeID]Ref       // identifiers that name a state, derived, parameter or local
	Calls map[ir.NodeID]ir.NodeID // action call node -> the action declaration

	// Deps maps the root of each reactive expression (a UI prop value or a
	// derived value) to the states and derived values it reads directly.
	Deps map[ir.NodeID][]string
	// DerivedOrder lists the derived values with dependencies first.
	DerivedOrder []string
	// ForSources maps each For node to its write-back source.
	ForSources map[ir.NodeID]ForSource
	// Partial is set when the tree had structure errors: the declarations,
	// expressions and UI nodes that contain them were not type checked, so
	// the side tables are incomplete.
	Partial bool
}

// Check runs the structure pass and then the type pass. Where the structure
// pass found errors, the type pass skips the declarations, expressions and
// UI nodes that contain them (they are already reported) and checks the
// rest, so one run shows every error and a mistake is still reported once.
// A skipped declaration keeps its name with the type Invalid, which matches
// everything, so uses of it do not cascade. Typed.Partial says the result is
// incomplete.
func Check(t *ir.Tree, sc Scale) (*Typed, []diag.Diagnostic) {
	ds, taint, opaque := structureTaint(t)
	typed, more := typeCheck(t, sc, taint, opaque)
	ds = append(ds, more...)
	diag.Sort(ds)
	if len(ds) > diag.Limit {
		ds = ds[:diag.Limit]
	}
	return typed, ds
}
