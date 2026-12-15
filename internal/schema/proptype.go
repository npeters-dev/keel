package schema

import (
	"fmt"
	"strings"
)

// PropType says what a prop's value is. It is a sealed set of variants.
type PropType interface {
	propType()
	// Shape is the structural form the value may take. Typing is checked
	// later; the structure pass only uses the shape.
	Shape() Accept
	String() string
}

var valueShape = Accept{
	Classes: []Class{ClassExpr},
	Atoms:   []Atom{AtomInt, AtomStr, AtomBool, AtomIdent},
}

// Value is an expression of type T. Const means a literal is required.
type Value struct {
	T     TypeSpec
	Const bool
}

func (Value) propType() {}
func (v Value) Shape() Accept {
	s := valueShape
	s.Type = v.T
	return s
}
func (v Value) String() string {
	if v.Const {
		if _, ok := v.T.(ofPropType); ok {
			return "a literal of " + v.T.String()
		}
		return "a literal " + v.T.String()
	}
	return v.T.String()
}

// Name is a declared name, not a reference. Values, if set, restricts it
// to a closed set of identifiers.
type Name struct{ Values []string }

func (Name) propType()     {}
func (Name) Shape() Accept { return Accept{Atoms: []Atom{AtomIdent}} }
func (n Name) String() string {
	if len(n.Values) > 0 {
		return "name in {" + strings.Join(n.Values, " ") + "}"
	}
	return "name"
}

// TypeExpr is a type node: an Ident (Int, Str, Bool or a declared type) or
// a type constructor such as (List T).
type TypeExpr struct{}

func (TypeExpr) propType() {}
func (TypeExpr) Shape() Accept {
	return Accept{Classes: []Class{ClassType}, Atoms: []Atom{AtomIdent}}
}
func (TypeExpr) String() string { return "type" }

// Token is a style token drawn from one or more theme categories.
type Token struct{ Categories []string }

func (Token) propType()     {}
func (Token) Shape() Accept { return valueShape }
func (t Token) String() string {
	return "token(" + strings.Join(t.Categories, "|") + ")"
}

// Handler is an Action that runs on an event. Payload is the event payload
// type, or nil when the event carries none.
type Handler struct{ Payload TypeSpec }

func (Handler) propType() {}
func (Handler) Shape() Accept {
	s := valueShape
	s.Type = TAction
	return s
}
func (Handler) String() string { return "handler" }

// Path is a path expression: an Ident or (field path name). Writable
// means the path must be writable state.
type Path struct {
	T        TypeSpec
	Writable bool
}

func (Path) propType() {}
func (p Path) Shape() Accept {
	s := valueShape
	s.Type = p.T
	return s
}
func (p Path) String() string {
	if p.Writable {
		return "writable path " + p.T.String()
	}
	return "path " + p.T.String()
}

// OneOf is a symbol from a closed set, written (sym name).
type OneOf struct{ Values []string }

func (OneOf) propType()     {}
func (OneOf) Shape() Accept { return valueShape }
func (o OneOf) String() string {
	return "sym in {" + strings.Join(o.Values, " ") + "}"
}

// IntRange is an Int literal within [Lo, Hi].
type IntRange struct{ Lo, Hi int }

func (IntRange) propType()     {}
func (IntRange) Shape() Accept { return valueShape }
func (r IntRange) String() string {
	return fmt.Sprintf("an integer from %d to %d", r.Lo, r.Hi)
}
