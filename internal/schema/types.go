// Package schema is the single source of truth for the Keel language: node
// kinds, props, children, token categories and style groups. It is pure
// data. Behavior is referenced by hook name (Rule, Emit) and implemented in
// internal/check and internal/gen. See docs/compiler/schema-table.md.
package schema

// LanguageVersion is the version written by `(keel :version N)`.
const LanguageVersion = 1

// Class groups kinds by where they may appear.
type Class uint8

const (
	ClassFile   Class = iota // the pseudo-kind describing a whole file
	ClassUI                  // renders an element or an anchor: VStack, Text, If, For...
	ClassExpr                // expression forms: +, fmt, set, if...
	ClassDecl                // declarations: state, derived, action, type, theme...
	ClassType                // type constructors: List, Record, Enum
	ClassStruct              // structural helpers: then, else, case, param
)

var classNames = [...]string{"File", "UI", "Expr", "Decl", "Type", "Struct"}

func (c Class) String() string { return classNames[c] }

// Atom is the kind of an atom node a position may accept.
type Atom uint8

const (
	AtomInt Atom = iota
	AtomStr
	AtomBool
	AtomIdent
)

var atomNames = [...]string{"Int", "Str", "Bool", "Ident"}

func (a Atom) String() string { return atomNames[a] }

// Accept describes what may appear in a position: a child slot or a prop
// value. A list node is accepted if its head is listed in Heads, or its
// kind's class is in Classes and its head is not in Except. An atom is
// accepted if its kind is in Atoms. Type is the expected value type for
// expression positions (used by the type checker; nil means unconstrained).
type Accept struct {
	Classes []Class
	Heads   []string
	Except  []string
	Atoms   []Atom
	Type    TypeSpec
}

// AcceptsKind reports whether a list node of kind k is accepted.
func (a Accept) AcceptsKind(k *KindDef) bool {
	for _, e := range a.Except {
		if e == k.Head {
			return false
		}
	}
	for _, h := range a.Heads {
		if h == k.Head {
			return true
		}
	}
	for _, c := range a.Classes {
		if c == k.Class {
			return true
		}
	}
	return false
}

// AcceptsAtom reports whether an atom of the given kind is accepted.
func (a Accept) AcceptsAtom(at Atom) bool {
	for _, x := range a.Atoms {
		if x == at {
			return true
		}
	}
	return false
}

// Slot is one position in a node's ordered child sequence.
type Slot struct {
	Role     string // "body", "then", "param", "arg", "pred", ...
	Accept   Accept
	Min, Max int // Max < 0 means unbounded
}

// PropDef declares one prop.
type PropDef struct {
	Key      string
	Type     PropType
	Required bool
	A11y     bool   // a missing required prop is an accessibility error (A0101), not E0103
	CSS      string // CSS property for style props
	Class    string // atomic class prefix for style props
	CSSTrue  string // Bool props with a Class: the CSS value applied when true
	Doc      string
}

// Bind introduces a local name into scope for the node's descendants.
type Bind struct {
	Prop string   // the Name prop that holds the new name
	Type TypeSpec // the type of the new name
}

// Space is the namespace a declared name lives in.
type Space string

const (
	SpaceValue Space = "value" // state, derived, action
	SpaceType  Space = "type"
	SpaceTheme Space = "theme"
)

// Declares adds a global name.
type Declares struct {
	NameProp string
	Space    Space
	Type     TypeSpec // type of the name; nil for types, themes and actions
	Callable bool     // actions: invoked as (name args...)
}

// Attr is one fixed HTML attribute.
type Attr struct{ Name, Value string }

// HTMLSpec describes the element a simple kind renders to.
type HTMLSpec struct {
	Tag       string
	Class     string
	Attrs     []Attr   // fixed attributes
	Content   string   // the prop whose value is the element's text content
	BoolAttrs []string // props written as boolean attributes, such as disabled
}

// KindDef describes one node kind.
type KindDef struct {
	Head        string
	Class       Class
	Doc         string
	Example     string // minimal valid source; checked by tests, shown by `keel schema`
	Props       []PropDef
	OpenProps   PropType // non-nil: any other key is allowed with this value type
	Uses        []string // shared prop groups
	Children    []Slot
	Result      TypeSpec // result type of expression kinds; nil otherwise
	Binds       []Bind
	Declares    *Declares
	Interactive bool // needs an accessible name
	HTML        *HTMLSpec
	Rule, Emit  string // hook names; implemented outside this package
}

// GroupDef is a named set of props shared by several kinds.
type GroupDef struct {
	Name  string
	Doc   string
	Props []PropDef
}

// KeyForm says whether a token category is keyed by integers or symbols.
type KeyForm string

const (
	KeysInt KeyForm = "int"
	KeysSym KeyForm = "sym"
)

// Category is a closed token category; the theme supplies its scale.
type Category struct {
	Name string
	Keys KeyForm
	Doc  string
}
