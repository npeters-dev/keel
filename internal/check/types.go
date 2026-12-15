package check

import (
	"sort"
	"strings"
)

// Type is a Keel type. It is a sealed set: basic types, lists, records and
// enums.
type Type interface {
	String() string
	typ()
}

type basic string

func (basic) typ()             {}
func (b basic) String() string { return string(b) }

// The basic types. Invalid is the type of an expression that already had
// an error; it matches everything so one mistake produces one diagnostic.
var (
	Int     Type = basic("Int")
	Str     Type = basic("Str")
	Bool    Type = basic("Bool")
	Action  Type = basic("Action")
	Invalid Type = basic("invalid")
)

// ListType is (List Elem).
type ListType struct{ Elem Type }

func (*ListType) typ() {}
func (l *ListType) String() string {
	return "(List " + l.Elem.String() + ")"
}

// Field is one field of a record type.
type Field struct {
	Name string
	Type Type
}

// RecordType is a record. A declared record has a Name and is compared by
// name; an inline (Record ...) is compared field by field.
type RecordType struct {
	Name   string
	Fields []Field
}

func (*RecordType) typ() {}
func (r *RecordType) String() string {
	if r.Name != "" {
		return r.Name
	}
	var b strings.Builder
	b.WriteString("(Record")
	for _, f := range r.Fields {
		b.WriteString(" :" + f.Name + " " + f.Type.String())
	}
	b.WriteString(")")
	return b.String()
}

// Field returns the named field.
func (r *RecordType) Field(name string) (Field, bool) {
	for _, f := range r.Fields {
		if f.Name == name {
			return f, true
		}
	}
	return Field{}, false
}

// FieldNames lists the field names in declaration order.
func (r *RecordType) FieldNames() []string {
	out := make([]string, len(r.Fields))
	for i, f := range r.Fields {
		out[i] = f.Name
	}
	return out
}

// EnumType is an enum. A declared enum has a Name and is compared by name.
type EnumType struct {
	Name     string
	Variants []string
}

func (*EnumType) typ() {}
func (e *EnumType) String() string {
	if e.Name != "" {
		return e.Name
	}
	return "(Enum " + strings.Join(e.Variants, " ") + ")"
}

// Has reports whether v is a variant.
func (e *EnumType) Has(v string) bool {
	for _, x := range e.Variants {
		if x == v {
			return true
		}
	}
	return false
}

// IsInvalid reports whether t is the error type (or nil).
func IsInvalid(t Type) bool { return t == nil || t == Invalid }

// Equal reports whether two types are the same. Invalid equals everything.
func Equal(a, b Type) bool {
	if IsInvalid(a) || IsInvalid(b) {
		return true
	}
	switch x := a.(type) {
	case basic:
		y, ok := b.(basic)
		return ok && x == y
	case *ListType:
		y, ok := b.(*ListType)
		return ok && Equal(x.Elem, y.Elem)
	case *RecordType:
		y, ok := b.(*RecordType)
		if !ok {
			return false
		}
		if x == y {
			return true
		}
		if x.Name != "" || y.Name != "" {
			return x.Name == y.Name
		}
		if len(x.Fields) != len(y.Fields) {
			return false
		}
		for _, f := range x.Fields {
			g, ok := y.Field(f.Name)
			if !ok || !Equal(f.Type, g.Type) {
				return false
			}
		}
		return true
	case *EnumType:
		y, ok := b.(*EnumType)
		if !ok {
			return false
		}
		if x == y {
			return true
		}
		if x.Name != "" || y.Name != "" {
			return x.Name == y.Name
		}
		return sameSet(x.Variants, y.Variants)
	}
	return false
}

func sameSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	x, y := append([]string(nil), a...), append([]string(nil), b...)
	sort.Strings(x)
	sort.Strings(y)
	for i := range x {
		if x[i] != y[i] {
			return false
		}
	}
	return true
}

// isValueType reports whether t can be stored in state, derived values and
// records: everything except Action.
func isValueType(t Type) bool { return t != Action }

// displayable reports whether fmt can show a value of type t: Int, Str, Bool
// and the variants of an enum.
func displayable(t Type) bool {
	if _, ok := t.(*EnumType); ok {
		return true // shown as the variant's name
	}
	return t == Int || t == Str || t == Bool
}
