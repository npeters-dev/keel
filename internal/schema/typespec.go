package schema

// TypeSpec describes a type in the table. It is a sealed set of variants.
type TypeSpec interface {
	typeSpec()
	String() string
}

type basicType string

func (basicType) typeSpec()        {}
func (b basicType) String() string { return string(b) }

// Basic types.
var (
	TInt         TypeSpec = basicType("Int")
	TStr         TypeSpec = basicType("Str")
	TBool        TypeSpec = basicType("Bool")
	TAction      TypeSpec = basicType("Action")
	TAny         TypeSpec = basicType("Any")
	TDisplayable TypeSpec = basicType("Displayable") // Int, Str or Bool
)

type listType struct{ Elem TypeSpec }

func (listType) typeSpec()        {}
func (l listType) String() string { return "(List " + l.Elem.String() + ")" }

// TList is the type (List elem).
func TList(elem TypeSpec) TypeSpec { return listType{elem} }

type varType struct{ Name string }

func (varType) typeSpec()        {}
func (v varType) String() string { return v.Name }

// TVar is a type variable shared within one kind, such as T.
func TVar(name string) TypeSpec { return varType{name} }

type elemOfType struct{ Prop string }

func (elemOfType) typeSpec()        {}
func (e elemOfType) String() string { return "elem(:" + e.Prop + ")" }

// TElemOf is the element type of the list-typed sibling prop.
func TElemOf(prop string) TypeSpec { return elemOfType{prop} }

type ofPropType struct{ Prop string }

func (ofPropType) typeSpec()        {}
func (o ofPropType) String() string { return "type(:" + o.Prop + ")" }

// TOfProp is the type denoted by the sibling type-expression prop.
func TOfProp(prop string) TypeSpec { return ofPropType{prop} }

type ofChildType struct{ Role string }

func (ofChildType) typeSpec()        {}
func (o ofChildType) String() string { return "child(" + o.Role + ")" }

// TOfChild is the type of the expression in the named child slot.
func TOfChild(role string) TypeSpec { return ofChildType{role} }
